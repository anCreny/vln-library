package link

// Ответ на LinkResponse.
// Если Error == nil, значит
// ядро приняло запрос на сопряжение.
//
// WARN: Всегда проверяйте LinkKey
type LinkResponse struct {
	Data  LinkData `json:"data"`
	Error *string  `json:"string"`

	LinkKey string `json:"link_key"`
}

type LinkData struct {
	MTU       int    `json:"mtu"`
	VirtualIP string `json:"virtual_ip"`
	UDPPort   string `json:"udp_port"`
}

// Ядро приняло сопряжение.
//
// WARN: Всегда проверяйте LinkKey
type LinkAccept struct {
	LinkKey string `json:"link_key"`
}
