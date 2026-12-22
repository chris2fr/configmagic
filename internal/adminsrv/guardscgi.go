package adminsrv

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// The same check for a Fossil server spoken to in SCGI (a web server's scgi_pass in front of
// "fossil server --scgi"). The request's variables, REMOTE_USER among them, are passed on byte
// for byte: the guard reads them and adds nothing.

const scgiMaxHeader = 128 << 10

// GuardSCGI answers on l and forwards to the SCGI server at upstream (host:port).
func GuardSCGI(l net.Listener, upstream string) error {
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go guardSCGIConn(c, upstream)
	}
}

// scgiHead reads the netstring of variables; raw is what was read, to be sent on unchanged.
func scgiHead(r *bufio.Reader) (vars map[string]string, raw []byte, err error) {
	length := ""
	for {
		b, err := r.ReadByte()
		if err != nil {
			return nil, nil, err
		}
		if b == ':' {
			break
		}
		if b < '0' || b > '9' || len(length) > 7 {
			return nil, nil, errors.New("not SCGI")
		}
		length += string(b)
	}
	n, err := strconv.Atoi(length)
	if err != nil || n <= 0 || n > scgiMaxHeader {
		return nil, nil, errors.New("not SCGI")
	}
	block := make([]byte, n+1)
	if _, err := io.ReadFull(r, block); err != nil {
		return nil, nil, err
	}
	if block[n] != ',' || block[n-1] != 0 {
		return nil, nil, errors.New("not SCGI")
	}
	parts := strings.Split(string(block[:n-1]), "\x00")
	if len(parts)%2 != 0 {
		return nil, nil, errors.New("not SCGI")
	}
	vars = map[string]string{}
	for i := 0; i < len(parts); i += 2 {
		// a variable given twice could be read one way here and another by Fossil
		if _, twice := vars[parts[i]]; twice {
			return nil, nil, errors.New("not SCGI")
		}
		vars[parts[i]] = parts[i+1]
	}
	return vars, append([]byte(length+":"), block...), nil
}

// cgiAnswer is a ResponseWriter for the guard's own refusals, in the CGI form SCGI uses.
type cgiAnswer struct {
	header http.Header
	code   int
	body   bytes.Buffer
}

func (a *cgiAnswer) Header() http.Header         { return a.header }
func (a *cgiAnswer) WriteHeader(code int)        { a.code = code }
func (a *cgiAnswer) Write(b []byte) (int, error) { return a.body.Write(b) }

func guardSCGIConn(c net.Conn, upstream string) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(30 * time.Minute)) // a large sync takes a while
	br := bufio.NewReader(c)
	vars, raw, err := scgiHead(br)
	if err != nil {
		return
	}
	length, err := strconv.ParseInt(vars["CONTENT_LENGTH"], 10, 64)
	if vars["CONTENT_LENGTH"] == "" {
		length, err = 0, nil
	}
	if err != nil || length < 0 {
		return
	}
	// Fossil goes by PATH_INFO or REQUEST_URI according to what it is given: look at both
	uri, err := url.ParseRequestURI(vars["REQUEST_URI"])
	if err != nil {
		uri = &url.URL{Path: vars["REQUEST_URI"]}
	}
	query := uri.RawQuery
	if q := vars["QUERY_STRING"]; q != "" && q != query {
		query = strings.Trim(query+"&"+q, "&")
	}
	r := &http.Request{
		Method:        vars["REQUEST_METHOD"],
		URL:           &url.URL{Path: uri.Path + "/" + vars["PATH_INFO"], RawQuery: query},
		Header:        http.Header{},
		Body:          io.NopCloser(io.LimitReader(br, length)),
		ContentLength: length,
	}
	r.Header.Set("Content-Type", vars["CONTENT_TYPE"])
	r.Header.Set("Content-Encoding", vars["HTTP_CONTENT_ENCODING"])

	forwarded := false
	answer := &cgiAnswer{header: http.Header{}, code: http.StatusOK}
	GuardSecrets(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		forwarded = true
		up, err := net.DialTimeout("tcp", upstream, 10*time.Second)
		if err != nil {
			_, _ = io.WriteString(c, "Status: 502 Bad Gateway\r\nContent-Type: text/plain\r\n\r\nThe project server is not answering.\n")
			return
		}
		defer up.Close()
		go func() {
			if _, err := up.Write(raw); err == nil {
				_, _ = io.Copy(up, r.Body)
			}
		}()
		_, _ = io.Copy(c, up)
	})).ServeHTTP(answer, r)
	if forwarded {
		return
	}
	_, _ = fmt.Fprintf(c, "Status: %d %s\r\n", answer.code, http.StatusText(answer.code))
	_ = answer.header.Write(c)
	_, _ = fmt.Fprintf(c, "\r\n%s", answer.body.Bytes())
}
