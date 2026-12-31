package core

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

// vaultHub says which Hub and project a remote address is, when it is a Configmagic Hub's.
func vaultHub(remote string) (base, project string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(remote))
	if err != nil {
		return "", "", false
	}
	chosen, _ := url.Parse(chosenHub())
	if !teamHost(u.Host) && (chosen == nil || chosen.Host == "" || chosen.Host != u.Host) {
		return "", "", false
	}
	project, found := strings.CutPrefix(strings.Trim(u.Path, "/"), "f/")
	if !found || project == "" {
		return "", "", false
	}
	base, err = AdminURL(u.Scheme + "://" + u.Host + "/admin")
	return base, project, err == nil && base != ""
}

// vaultLock takes the Hub's lock on the project's vault. A server that is not a Hub, or a Hub
// too old to have locks, gives none: locked is then false. A lock held by someone else, or a
// refusal, is an error.
var vaultLock = func(remote string) (release func(), locked bool, err error) {
	none := func() {}
	base, project, ok := vaultHub(remote)
	if !ok {
		return none, false, nil
	}
	b, err := AdminOpAt(base, "vault-lock", map[string]string{"project": project})
	if err != nil {
		if err.Error() == "Not Found" || strings.Contains(err.Error(), "not data") {
			return none, false, nil
		}
		return none, false, err
	}
	var r struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(b, &r) != nil || r.ID == "" {
		return none, false, errors.New("the Hub gave no lock, so nothing was sent: try again")
	}
	return func() { _, _ = AdminOpAt(base, "vault-unlock", map[string]string{"project": project, "id": r.ID}) }, true, nil
}
