package adminsrv

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"os"
	"slices"
	"strings"
	"time"
)

// Notify says how to tell the administrators that somebody asks for access. Empty SMTP: nobody
// is e-mailed. The password is never in the configuration, only the name of the file holding it.
type Notify struct {
	SMTP         string // host:port; 465 is TLS from the start, anything else must offer STARTTLS
	From         string
	User         string // empty: no sign-in to the mail server
	PasswordFile string
}

// administrators is who is told about a request for a project: its own administrators and the
// global ones.
func (s *Server) administrators(project string) []string {
	var out []string
	us, _ := s.users(project)
	for _, u := range us {
		login := strings.ToLower(u.Login)
		if emailRe.MatchString(login) && strings.ContainsAny(u.Caps, "as") {
			out = append(out, login)
		}
	}
	for _, a := range readList(s.cfg.AdminsFile) {
		if emailRe.MatchString(a) {
			out = append(out, a)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// notifyRequest e-mails the administrators about a new request. It runs on the side: the person
// asking is never made to wait, nor told how it went.
func (s *Server) notifyRequest(r accessRequest) {
	if s.cfg.Notify.SMTP == "" {
		return
	}
	s.mail.Add(1)
	go func() {
		defer s.mail.Done()
		to := s.administrators(r.Project)
		for _, a := range to { // one message each: they do not learn of one another
			if err := s.cfg.Notify.send(a, requestMail(s.cfg.Notify.From, a, r, s.cfg.Discovery.AdminURL, time.Now())); err != nil {
				log.Printf("admin: e-mail about request %s was not sent: %v", r.ID, err)
				return // the mail server will refuse the others too
			}
		}
	}()
}

// notifyAnswer e-mails the person who asked, once an administrator has answered. Like the
// message to the administrators, it goes on the side.
func (s *Server) notifyAnswer(r accessRequest, accepted bool) {
	if s.cfg.Notify.SMTP == "" {
		return
	}
	s.mail.Add(1)
	go func() {
		defer s.mail.Done()
		msg := answerMail(s.cfg.Notify.From, r, accepted, s.projectURL(r.Project), time.Now())
		if err := s.cfg.Notify.send(r.Email, msg); err != nil {
			log.Printf("admin: the answer to request %s was not sent: %v", r.ID, err)
		}
	}()
}

func answerMail(from string, r accessRequest, accepted bool, projectURL string, now time.Time) []byte {
	var body bytes.Buffer
	subject := "access refused / accès refusé"
	if accepted {
		subject = "access granted / accès accordé"
		fmt.Fprintf(&body, "You now have access to the project %s. Sign in with %s.\nVous avez maintenant accès au projet %s. Connectez-vous avec %s.\n", r.Project, r.Email, r.Project, r.Email)
		if projectURL != "" {
			fmt.Fprintf(&body, "\n%s\n", projectURL)
		}
	} else {
		fmt.Fprintf(&body, "Your request for access to the project %s was not accepted. To know why, ask the person who runs it.\nVotre demande d'accès au projet %s n'a pas été acceptée. Pour en connaître la raison, adressez-vous à la personne qui s'en occupe.\n", r.Project, r.Project)
	}
	return mailMessage(from, r.Email, "ConfigMagic: "+subject+" – "+r.Project, body.Bytes(), now)
}

// mailMessage puts a plain text into a message. Nothing a person typed goes in a header.
func mailMessage(from, to, subject string, body []byte, now time.Time) []byte {
	var m bytes.Buffer
	fmt.Fprintf(&m, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nAuto-Submitted: auto-generated\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n",
		from, to, mime.QEncoding.Encode("utf-8", subject), now.Format(time.RFC1123Z))
	q := quotedprintable.NewWriter(&m)
	_, _ = q.Write(body)
	_ = q.Close()
	return m.Bytes()
}

// requestMail writes the message. Everything the person typed goes in the body, never in a header;
// the address and the project name have been checked against their patterns.
func requestMail(from, to string, r accessRequest, adminURL string, now time.Time) []byte {
	var body bytes.Buffer
	fmt.Fprintf(&body, "%s asks for access to the project %s.\n%s demande l'accès au projet %s.\n\n", r.Email, r.Project, r.Email, r.Project)
	if r.Message != "" {
		fmt.Fprintf(&body, "Message:\n%s\n\n", "> "+strings.ReplaceAll(r.Message, "\n", "\n> "))
	}
	if adminURL != "" {
		fmt.Fprintf(&body, "Accept or refuse / Accepter ou refuser : %s\n", adminURL)
	}
	return mailMessage(from, to, "ConfigMagic: access request / demande d'accès – "+r.Project, body.Bytes(), now)
}

// send delivers one message, over TLS unless the mail server is this machine.
func (n Notify) send(to string, msg []byte) error {
	host, port, err := net.SplitHostPort(n.SMTP)
	if err != nil {
		return err
	}
	conn, err := (&net.Dialer{Timeout: 20 * time.Second}).Dial("tcp", n.SMTP)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(time.Minute))
	tc := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	if port == "465" {
		conn = tls.Client(conn, tc)
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	local := host == "localhost" || net.ParseIP(host).IsLoopback()
	if port != "465" {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tc); err != nil && !local {
				return err
			}
		} else if !local {
			return errors.New("the mail server does not offer STARTTLS")
		}
	}
	if n.User != "" {
		b, err := os.ReadFile(n.PasswordFile)
		if err != nil {
			return errors.New("the mail password file cannot be read")
		}
		if err := c.Auth(smtp.PlainAuth("", n.User, strings.TrimRight(string(b), "\r\n"), host)); err != nil {
			return err
		}
	}
	if err := c.Mail(n.From); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}
