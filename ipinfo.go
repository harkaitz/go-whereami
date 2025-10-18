package whereami

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type IPInfo struct {
	Response IPInfoResponse
	Settings IPInfoSettings
}

type IPInfoResponse struct {
	IP       string  `json:"ip"`
	City     string  `json:"city"`
	Region   string  `json:"region"`
	Country  string  `json:"country"`
	Loc      string  `json:"loc"` // "lat,lon" as a string
	Org      string  `json:"org"`
	Postal   string  `json:"postal"`
	Timezone string  `json:"timezone"`
}

type IPInfoSettings struct {
	URL   string
	Token string
}

func (i *IPInfo) ConfigEnv() (err error) {
	// TODO: Get token from $IPINFO_TOKEN
	return
}

func (i *IPInfo) ConfigJSON(json string) (err error) {
	// TODO: Read the token.
	return
}

func (i *IPInfo) GetURL() (url string) {
	if i.Settings.URL != "" {
		url = i.Settings.URL
	} else {
		url = "https://ipinfo.io/json"
	}
	if i.Settings.Token != "" {
		url += "?token=" + i.Settings.Token
	}
	return
}

func (i *IPInfo) Sync() (err error) {
	var resp *http.Response

	resp, err = http.Get(i.GetURL())
	if err != nil { return }
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("IPInfo returned %s", resp.Status)
		return
	}

	err = json.NewDecoder(resp.Body).Decode(&i.Response)
	if err != nil {
		err = fmt.Errorf("Decode error: %v", err)
		return
	}

	return
}

func (i *IPInfo) GetCoordinates() (coor string, extra string, err error) {
	return i.Response.Loc, "ipinfo.io", nil
}
