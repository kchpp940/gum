package session

type Options struct {
	Record       string `help:"Record interactive session to file" default:"" env:"GUM_RECORD"`
	Replay       string `help:"Replay interactive session from file" default:"" env:"GUM_REPLAY"`
	SessionDesc  string `help:"Description for the recorded session" default:"" env:"GUM_SESSION_DESC"`
}

type ChooseArgs struct {
	Options          []string      `json:"options"`
	Limit            int           `json:"limit"`
	Height           int           `json:"height"`
	Cursor           string        `json:"cursor"`
	Header           string        `json:"header"`
	SelectedPrefix   string        `json:"selected_prefix"`
	UnselectedPrefix string        `json:"unselected_prefix"`
	CursorPrefix     string        `json:"cursor_prefix"`
	Selected         []string      `json:"selected"`
	Ordered          bool          `json:"ordered"`
	SelectIfOne      bool          `json:"select_if_one"`
	InputDelimiter   string        `json:"input_delimiter"`
	OutputDelimiter  string        `json:"output_delimiter"`
	LabelDelimiter   string        `json:"label_delimiter"`
	Timeout          string        `json:"timeout"`
	NoLimit          bool          `json:"no_limit"`
	ShowHelp         bool          `json:"show_help"`
}

type InputArgs struct {
	Placeholder string `json:"placeholder"`
	Prompt      string `json:"prompt"`
	Value       string `json:"value"`
	CharLimit   int    `json:"char_limit"`
	Width       int    `json:"width"`
	Password    bool   `json:"password"`
	Header      string `json:"header"`
	ShowHelp    bool   `json:"show_help"`
	Timeout     string `json:"timeout"`
}

type ConfirmArgs struct {
	Prompt      string `json:"prompt"`
	Default     bool   `json:"default"`
	ShowOutput  bool   `json:"show_output"`
	Affirmative string `json:"affirmative"`
	Negative    string `json:"negative"`
	ShowHelp    bool   `json:"show_help"`
	Timeout     string `json:"timeout"`
}

type FilterArgs struct {
	Options           []string `json:"options"`
	Indicator         string   `json:"indicator"`
	Limit             int      `json:"limit"`
	NoLimit           bool     `json:"no_limit"`
	SelectIfOne       bool     `json:"select_if_one"`
	Selected          []string `json:"selected"`
	ShowHelp          bool     `json:"show_help"`
	Strict            bool     `json:"strict"`
	SelectedPrefix    string   `json:"selected_prefix"`
	UnselectedPrefix  string   `json:"unselected_prefix"`
	Header            string   `json:"header"`
	Placeholder       string   `json:"placeholder"`
	Prompt            string   `json:"prompt"`
	Width             int      `json:"width"`
	Height            int      `json:"height"`
	Value             string   `json:"value"`
	Reverse           bool     `json:"reverse"`
	Fuzzy             bool     `json:"fuzzy"`
	FuzzySort         bool     `json:"fuzzy_sort"`
	InputDelimiter    string   `json:"input_delimiter"`
	OutputDelimiter   string   `json:"output_delimiter"`
	Timeout           string   `json:"timeout"`
}

type PagerArgs struct {
	Content         string `json:"content"`
	ShowLineNumbers bool   `json:"show_line_numbers"`
	SoftWrap        bool   `json:"soft_wrap"`
	Timeout         string `json:"timeout"`
}

type WriteArgs struct {
	Placeholder     string `json:"placeholder"`
	Prompt          string `json:"prompt"`
	Value           string `json:"value"`
	ShowLineNumbers bool   `json:"show_line_numbers"`
	CharLimit       int    `json:"char_limit"`
	MaxLines        int    `json:"max_lines"`
	Width           int    `json:"width"`
	Height          int    `json:"height"`
	Header          string `json:"header"`
	ShowHelp        bool   `json:"show_help"`
	Timeout         string `json:"timeout"`
}

type FileArgs struct {
	Path        string `json:"path"`
	File        bool   `json:"file"`
	Directory   bool   `json:"directory"`
	Height      int    `json:"height"`
	Cursor      string `json:"cursor"`
	Permissions bool   `json:"permissions"`
	Size        bool   `json:"size"`
	All         bool   `json:"all"`
	Header      string `json:"header"`
	ShowHelp    bool   `json:"show_help"`
	Timeout     string `json:"timeout"`
}

type TableArgs struct {
	File            string   `json:"file"`
	Columns         []string `json:"columns"`
	Widths          []int    `json:"widths"`
	Separator       string   `json:"separator"`
	Border          string   `json:"border"`
	Print           bool     `json:"print"`
	Height          int      `json:"height"`
	ReturnColumn    int      `json:"return_column"`
	HideCount       bool     `json:"hide_count"`
	LazyQuotes      bool     `json:"lazy_quotes"`
	FieldsPerRecord int      `json:"fields_per_record"`
	ShowHelp        bool     `json:"show_help"`
	Timeout         string   `json:"timeout"`
}
