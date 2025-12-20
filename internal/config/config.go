package config

type Config struct {
	App        AppConfig        `yaml:"app"`
	Schedule   ScheduleConfig   `yaml:"schedule"`
	Limits     LimitsConfig     `yaml:"limits"`
	Browser    BrowserConfig    `yaml:"browser"`
	Search     SearchConfig     `yaml:"search"`
	Connection ConnectionConfig `yaml:"connection"`
	Messaging  MessagingConfig  `yaml:"messaging"`
	State      StateConfig      `yaml:"state"`
}

type AppConfig struct {
	Environment string `yaml:"environment"`
}

type ScheduleConfig struct {
	StartHour int `yaml:"start_hour"`
	EndHour   int `yaml:"end_hour"`
}

type LimitsConfig struct {
	MaxConnectionsPerDay int `yaml:"max_connections_per_day"`
	CooldownSeconds     int `yaml:"cooldown_seconds"`
}

type BrowserConfig struct {
	Headless       bool `yaml:"headless"`
	ViewportWidth  int  `yaml:"viewport_width"`
	ViewportHeight int  `yaml:"viewport_height"`
}

type SearchConfig struct {
	Keywords string `yaml:"keywords"`
	JobTitle string `yaml:"job_title"`
	Company  string `yaml:"company"`
	Location string `yaml:"location"`
	MaxPages int    `yaml:"max_pages"`
}

type ConnectionConfig struct {
	DefaultNote string `yaml:"default_note"`
	MaxNoteLength int  `yaml:"max_note_length"`
}

type MessagingConfig struct {
	Enabled     bool     `yaml:"enabled"`
	Templates   []string `yaml:"templates"`
	DelayHours  int      `yaml:"delay_hours"` // Hours to wait after connection accepted
}

type StateConfig struct {
	DBPath string `yaml:"db_path"`
}
