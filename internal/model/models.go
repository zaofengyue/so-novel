package model

type AppConfig struct {
	Version              string `json:"version"`
	AutoUpdate           int    `json:"autoUpdate"`
	GhProxy              string `json:"ghProxy"`
	CfBypass             string `json:"cfBypass"`
	DownloadPath         string `json:"downloadPath"`
	ExtName              string `json:"extName"`
	TxtEncoding          string `json:"txtEncoding"`
	PreserveChapterCache int    `json:"preserveChapterCache"`
	EnableProgressbar    int    `json:"enableProgressbar"`
	Language             string `json:"language"`
	ActiveRules          string `json:"activeRules"`
	SourceId             int    `json:"sourceId"`
	SearchLimit          int    `json:"searchLimit"`
	SearchFilter         int    `json:"searchFilter"`
	Concurrency          int    `json:"concurrency"`
	MinInterval          int    `json:"minInterval"`
	MaxInterval          int    `json:"maxInterval"`
	EnableRetry          int    `json:"enableRetry"`
	MaxRetries           int    `json:"maxRetries"`
	RetryMinInterval     int    `json:"retryMinInterval"`
	RetryMaxInterval     int    `json:"retryMaxInterval"`
	WebEnabled           int    `json:"webEnabled"`
	WebHost              string `json:"webHost"`
	WebPort              int    `json:"webPort"`
	WebToken             string `json:"webToken"`
	QidianCookie         string `json:"qidianCookie"`
	ProxyEnabled         int    `json:"proxyEnabled"`
	ProxyHost            string `json:"proxyHost"`
	ProxyPort            int    `json:"proxyPort"`
}

type Rule struct {
	ID        int          `json:"id"`
	URL       string       `json:"url"`
	Name      string       `json:"name"`
	Comment   string       `json:"comment"`
	Language  string       `json:"language"`
	NeedProxy bool         `json:"needProxy"`
	Disabled  bool         `json:"disabled"`
	Search    *SearchRule  `json:"search"`
	Book      *BookRule    `json:"book"`
	Toc       *TocRule     `json:"toc"`
	Chapter   *ChapterRule `json:"chapter"`
	Crawl     *CrawlRule   `json:"crawl"`
}

type SearchRule struct {
	Disabled       bool   `json:"disabled"`
	BaseURI        string `json:"baseUri"`
	Timeout        int    `json:"timeout"`
	URL            string `json:"url"`
	Method         string `json:"method"`
	Data           string `json:"data"`
	Cookies        string `json:"cookies"`
	Result         string `json:"result"`
	BookName       string `json:"bookName"`
	Author         string `json:"author"`
	Category       string `json:"category"`
	LatestChapter  string `json:"latestChapter"`
	LastUpdateTime string `json:"lastUpdateTime"`
	Status         string `json:"status"`
	WordCount      string `json:"wordCount"`
	NextPage       string `json:"nextPage"`
}

type BookRule struct {
	BaseURI          string `json:"baseUri"`
	Timeout          int    `json:"timeout"`
	URL              string `json:"url"`
	BookName         string `json:"bookName"`
	Author           string `json:"author"`
	Intro            string `json:"intro"`
	Category         string `json:"category"`
	CoverURL         string `json:"coverUrl"`
	LatestChapter    string `json:"latestChapter"`
	LatestChapterURL string `json:"latestChapterUrl"`
	LastUpdateTime   string `json:"lastUpdateTime"`
	Status           string `json:"status"`
}

type TocRule struct {
	BaseURI  string `json:"baseUri"`
	Timeout  int    `json:"timeout"`
	URL      string `json:"url"`
	List     string `json:"list"`
	Item     string `json:"item"`
	IsDesc   bool   `json:"isDesc"`
	NextPage string `json:"nextPage"`
}

type ChapterRule struct {
	BaseURI            string `json:"baseUri"`
	Timeout            int    `json:"timeout"`
	Title              string `json:"title"`
	Content            string `json:"content"`
	ParagraphTagClosed bool   `json:"paragraphTagClosed"`
	ParagraphTag       string `json:"paragraphTag"`
	FilterTxt          string `json:"filterTxt"`
	FilterTag          string `json:"filterTag"`
	NextPage           string `json:"nextPage"`
	NextPageInJs       string `json:"nextPageInJs"`
	NextChapterLink    string `json:"nextChapterLink"`
}

type CrawlRule struct {
	Concurrency      *int `json:"concurrency"`
	MinInterval      *int `json:"minInterval"`
	MaxInterval      *int `json:"maxInterval"`
	MaxAttempts      *int `json:"maxAttempts"`
	RetryMinInterval *int `json:"retryMinInterval"`
	RetryMaxInterval *int `json:"retryMaxInterval"`
}

type SearchResult struct {
	SourceID       int    `json:"sourceId"`
	SourceName     string `json:"sourceName"`
	URL            string `json:"url"`
	BookName       string `json:"bookName"`
	Author         string `json:"author"`
	Intro          string `json:"intro"`
	Category       string `json:"category"`
	LatestChapter  string `json:"latestChapter"`
	LastUpdateTime string `json:"lastUpdateTime"`
	Status         string `json:"status"`
	WordCount      string `json:"wordCount"`
}

type BookInfo struct {
	URL            string `json:"url"`
	BookName       string `json:"bookName"`
	Author         string `json:"author"`
	Intro          string `json:"intro"`
	Category       string `json:"category"`
	CoverURL       string `json:"coverUrl"`
	LatestChapter  string `json:"latestChapter"`
	LastUpdateTime string `json:"lastUpdateTime"`
	Status         string `json:"status"`
}

type Chapter struct {
	Order   int    `json:"order"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

type SourceInfo struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	URL             string `json:"url"`
	Comment         string `json:"comment"`
	NeedProxy       bool   `json:"needProxy"`
	Disabled        bool   `json:"disabled"`
	SearchSupported bool   `json:"searchSupported"`
	Delay           *int   `json:"delay"`
	Code            *int   `json:"code"`
}

type DownloadTaskStatus string

const (
	TaskQueued    DownloadTaskStatus = "QUEUED"
	TaskRunning   DownloadTaskStatus = "RUNNING"
	TaskCompleted DownloadTaskStatus = "COMPLETED"
	TaskFailed    DownloadTaskStatus = "FAILED"
	TaskCancelled DownloadTaskStatus = "CANCELLED"
)

type DownloadTaskInfo struct {
	TaskID         string             `json:"taskId"`
	URL            string             `json:"url"`
	SourceID       int                `json:"sourceId"`
	SourceName     string             `json:"sourceName"`
	BookName       string             `json:"bookName"`
	Author         string             `json:"author"`
	Format         string             `json:"format"`
	StartChapter   *int               `json:"startChapter,omitempty"`
	EndChapter     *int               `json:"endChapter,omitempty"`
	Status         DownloadTaskStatus `json:"status"`
	Completed      int64              `json:"completed"`
	Total          int                `json:"total"`
	Message        string             `json:"message"`
	ElapsedSeconds *float64           `json:"elapsedSeconds,omitempty"`
	CreatedAt      int64              `json:"createdAt"`
	UpdatedAt      int64              `json:"updatedAt"`
}

type LocalBookItem struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	Timestamp int64  `json:"timestamp"`
}

type BatchDownloadRequest struct {
	Lines       []string `json:"lines"`
	SourceID    *int     `json:"sourceId"`
	Format      string   `json:"format"`
	Language    string   `json:"language"`
	Concurrency *int     `json:"concurrency"`
}
