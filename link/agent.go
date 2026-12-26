package link

// Запрос сопряжения.
// Агент отправляет ядру
// для инициализации процесса сопряжения.
//
// WARN: Всегда проверяйте LinkKey
type LinkRequest struct {
	Name string  `json:"name"`
	MAC  [6]byte `json:"mac"`

	LinkKey string `json:"link_key"`
}

// Тестовая UDP датаграмма для проверки
// канала пересылки данных.
//
// WARN: Всегда проверяйте LinkKey
type LinkTestDatagram struct {
	LinkKey string `json:"link_key"`
}
