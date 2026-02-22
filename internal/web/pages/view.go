package pages

type GalleryItem struct {
	Name    string
	Type    string
	SubType string
	Date    string
	Src     string
}

type GalleryQuery struct {
	Type     string
	SubTypes []string
	Year     string
	Date     string
	Search   string
	Sort     string
	Order    string
	Page     int
}

type GallerySubTypeOption struct {
	ID      string
	Value   string
	Label   string
	Checked bool
}

type GalleryPagination struct {
	Total      int
	Page       int
	HasPrev    bool
	HasNext    bool
	PrevURL    string
	NextURL    string
	ResultType string
}

type GalleryPageData struct {
	MediaCount        int
	LibraryCount      int
	Items             []GalleryItem
	SubTypeOptions    []GallerySubTypeOption
	SubTypeAllChecked bool
	Query             GalleryQuery
	Pagination        GalleryPagination
}

type SettingsPageData struct {
	ConfigPath   string
	LibraryPaths string
	Theme        string
	DefaultSort  string
	DefaultView  string
	Pagination   string
	SpeedMS      int
	Transition   string
	Autoplay     bool
	Loop         bool
	MediaCount   int
	LocalURL     string
	LANURL       string
	LANQRURL     string
	Saved        bool
	HasError     bool
	ErrorMessage string
	LibraryCount int
}
