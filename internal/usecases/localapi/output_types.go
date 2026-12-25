package localapi

import "dotnote/internal/domain"

type StateOutputData struct {
	Enabled  bool   `json:"enabled"`
	Port     int    `json:"port"`
	ReadOnly bool   `json:"readOnly"`
	Token    string `json:"token"`
	Addr     string `json:"addr"`
	Running  bool   `json:"running"`
}

func toStateOutputData(settings domain.LocalAPISettings, token, address string) StateOutputData {
	data := StateOutputData{Enabled: settings.Enabled, Port: settings.Port, ReadOnly: settings.ReadOnly, Token: token, Running: address != ""}
	if address != "" {
		data.Addr = "http://" + address
	}
	return data
}
