package models

import (
	"time"
)

// Event represents a Polymarket event
type Event struct {
	EventID   int64     `json:"event_id" db:"event_id"`
	Slug      string    `json:"slug" db:"slug"`
	Title     string    `json:"title" db:"title"`
	NegRisk   bool      `json:"neg_risk" db:"neg_risk"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Market represents a Polymarket market
type Market struct {
	ConditionID     string    `json:"condition_id" db:"condition_id"`
	EventID         int64     `json:"event_id" db:"event_id"`
	Slug            string    `json:"slug" db:"slug"`
	Title           string    `json:"title" db:"title"`
	Closed          bool      `json:"closed" db:"closed"`
	Resolved        bool      `json:"resolved" db:"resolved"`
	ResolvedOutcome string    `json:"resolved_outcome" db:"resolved_outcome"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// Trade represents a Polymarket trade
type Trade struct {
	ID              int64     `json:"id" db:"id"`
	TransactionHash string    `json:"transaction_hash" db:"transaction_hash"`
	ConditionID     string    `json:"condition_id" db:"condition_id"`
	ProxyWallet     string    `json:"proxy_wallet" db:"proxy_wallet"`
	Side            string    `json:"side" db:"side"`
	Price           float64   `json:"price" db:"price"`
	Size            float64   `json:"size" db:"size"`
	Timestamp       time.Time `json:"ts" db:"ts"`

	// Enhanced fields from websocket data
	AssetID      string `json:"asset_id" db:"asset_id"`           // ERC1155 token ID
	EventSlug    string `json:"event_slug" db:"event_slug"`       // Event slug
	MarketSlug   string `json:"market_slug" db:"market_slug"`     // Market slug
	Title        string `json:"title" db:"title"`                 // Event title
	Outcome      string `json:"outcome" db:"outcome"`             // Human readable outcome
	OutcomeIndex int    `json:"outcome_index" db:"outcome_index"` // Outcome index
	Icon         string `json:"icon" db:"icon"`                   // Market icon URL

	// User information
	UserName      string `json:"user_name" db:"user_name"`           // User display name
	UserBio       string `json:"user_bio" db:"user_bio"`             // User bio
	UserPseudonym string `json:"user_pseudonym" db:"user_pseudonym"` // User pseudonym
	ProfileImage  string `json:"profile_image" db:"profile_image"`   // User profile image

	// Calculated fields
	TradeValue   float64 `json:"trade_value" db:"trade_value"`       // size * price
	IsLargeTrade bool    `json:"is_large_trade" db:"is_large_trade"` // Above threshold

	// Metadata
	CreatedAt time.Time `json:"created_at" db:"created_at"` // When record was created
	Source    string    `json:"source" db:"source"`         // "websocket" or "api"
}

// LiveTrade represents a live trade captured above threshold
type LiveTrade struct {
	ID              int64     `json:"id" db:"id"`
	TransactionHash string    `json:"transaction_hash" db:"transaction_hash"`
	ConditionID     string    `json:"condition_id" db:"condition_id"`
	ProxyWallet     string    `json:"proxy_wallet" db:"proxy_wallet"`
	Side            string    `json:"side" db:"side"`
	Price           float64   `json:"price" db:"price"`
	Size            float64   `json:"size" db:"size"`
	Timestamp       time.Time `json:"timestamp" db:"timestamp"`

	// Market context
	EventSlug    string `json:"event_slug" db:"event_slug"`
	MarketSlug   string `json:"market_slug" db:"market_slug"`
	Title        string `json:"title" db:"title"`
	Outcome      string `json:"outcome" db:"outcome"`
	OutcomeIndex int    `json:"outcome_index" db:"outcome_index"`

	// User info
	UserName      string `json:"user_name" db:"user_name"`
	UserPseudonym string `json:"user_pseudonym" db:"user_pseudonym"`
	ProfileImage  string `json:"profile_image" db:"profile_image"`

	// Calculated fields
	TradeValue       float64 `json:"trade_value" db:"trade_value"`             // size * price
	CaptureThreshold float64 `json:"capture_threshold" db:"capture_threshold"` // threshold that triggered capture

	// Metadata
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Source    string    `json:"source" db:"source"`
}

// TraderStats represents trader statistics
type TraderStats struct {
	ProxyWallet string    `json:"proxy_wallet" db:"proxy_wallet"`
	TotalTrades int       `json:"total_trades" db:"total_trades"`
	WinTrades   int       `json:"win_trades" db:"win_trades"`
	WinRate     float64   `json:"win_rate" db:"win_rate"`
	StakeElo    float64   `json:"stake_elo" db:"stake_elo"`
	LastUpdated time.Time `json:"last_updated" db:"last_updated"`
}

// Polymarket API Response Types

// GammaEvent represents an event from Gamma API
type GammaEvent struct {
	ID                string        `json:"id"`
	Ticker            string        `json:"ticker"`
	Slug              string        `json:"slug"`
	Title             string        `json:"title"`
	Subtitle          string        `json:"subtitle"`
	Description       string        `json:"description"`
	ResolutionSource  string        `json:"resolutionSource"`
	StartDate         time.Time     `json:"startDate"`
	CreationDate      time.Time     `json:"creationDate"`
	EndDate           time.Time     `json:"endDate"`
	Image             string        `json:"image"`
	Icon              string        `json:"icon"`
	Active            bool          `json:"active"`
	Closed            bool          `json:"closed"`
	Archived          bool          `json:"archived"`
	New               bool          `json:"new"`
	Featured          bool          `json:"featured"`
	Restricted        bool          `json:"restricted"`
	Liquidity         float64       `json:"liquidity"`
	Volume            float64       `json:"volume"`
	OpenInterest      float64       `json:"openInterest"`
	SortBy            string        `json:"sortBy"`
	Category          string        `json:"category"`
	Subcategory       string        `json:"subcategory"`
	IsTemplate        bool          `json:"isTemplate"`
	TemplateVariables string        `json:"templateVariables"`
	PublishedAt       string        `json:"published_at"`
	CreatedBy         string        `json:"createdBy"`
	UpdatedBy         string        `json:"updatedBy"`
	CreatedAt         time.Time     `json:"createdAt"`
	UpdatedAt         time.Time     `json:"updatedAt"`
	CommentsEnabled   bool          `json:"commentsEnabled"`
	Competitive       int           `json:"competitive"`
	Volume24Hr        float64       `json:"volume24hr"`
	Volume1Wk         float64       `json:"volume1wk"`
	Volume1Mo         float64       `json:"volume1mo"`
	Volume1Yr         float64       `json:"volume1yr"`
	FeaturedImage     string        `json:"featuredImage"`
	DisqusThread      string        `json:"disqusThread"`
	ParentEvent       string        `json:"parentEvent"`
	EnableOrderBook   bool          `json:"enableOrderBook"`
	LiquidityAmm      int           `json:"liquidityAmm"`
	LiquidityClob     int           `json:"liquidityClob"`
	NegRisk           bool          `json:"negRisk"`
	NegRiskMarketID   string        `json:"negRiskMarketID"`
	NegRiskFeeBips    int           `json:"negRiskFeeBips"`
	CommentCount      int           `json:"commentCount"`
	SubEvents         []string      `json:"subEvents"`
	Markets           []GammaMarket `json:"markets"`
}

// GammaMarket represents a market from Gamma API
type GammaMarket struct {
	ID                           string       `json:"id"`
	Question                     string       `json:"question"`
	ConditionID                  string       `json:"conditionId"`
	Slug                         string       `json:"slug"`
	TwitterCardImage             string       `json:"twitterCardImage"`
	ResolutionSource             string       `json:"resolutionSource"`
	EndDate                      time.Time    `json:"endDate"`
	Category                     string       `json:"category"`
	AmmType                      string       `json:"ammType"`
	Liquidity                    string       `json:"liquidity"`
	SponsorName                  string       `json:"sponsorName"`
	SponsorImage                 string       `json:"sponsorImage"`
	StartDate                    time.Time    `json:"startDate"`
	XAxisValue                   string       `json:"xAxisValue"`
	YAxisValue                   string       `json:"yAxisValue"`
	DenominationToken            string       `json:"denominationToken"`
	Fee                          string       `json:"fee"`
	Image                        string       `json:"image"`
	Icon                         string       `json:"icon"`
	LowerBound                   string       `json:"lowerBound"`
	UpperBound                   string       `json:"upperBound"`
	Description                  string       `json:"description"`
	Outcomes                     string       `json:"outcomes"`
	OutcomePrices                string       `json:"outcomePrices"`
	Volume                       string       `json:"volume"`
	Active                       bool         `json:"active"`
	MarketType                   string       `json:"marketType"`
	FormatType                   string       `json:"formatType"`
	LowerBoundDate               string       `json:"lowerBoundDate"`
	UpperBoundDate               string       `json:"upperBoundDate"`
	Closed                       bool         `json:"closed"`
	MarketMakerAddress           string       `json:"marketMakerAddress"`
	CreatedBy                    int          `json:"createdBy"`
	UpdatedBy                    int          `json:"updatedBy"`
	CreatedAt                    time.Time    `json:"createdAt"`
	UpdatedAt                    time.Time    `json:"updatedAt"`
	ClosedTime                   string       `json:"closedTime"`
	WideFormat                   bool         `json:"wideFormat"`
	New                          bool         `json:"new"`
	MailchimpTag                 string       `json:"mailchimpTag"`
	Featured                     bool         `json:"featured"`
	Archived                     bool         `json:"archived"`
	ResolvedBy                   string       `json:"resolvedBy"`
	Restricted                   bool         `json:"restricted"`
	MarketGroup                  int          `json:"marketGroup"`
	GroupItemTitle               string       `json:"groupItemTitle"`
	GroupItemThreshold           string       `json:"groupItemThreshold"`
	QuestionID                   string       `json:"questionID"`
	UmaEndDate                   string       `json:"umaEndDate"`
	EnableOrderBook              bool         `json:"enableOrderBook"`
	OrderPriceMinTickSize        float64      `json:"orderPriceMinTickSize"`
	OrderMinSize                 float64      `json:"orderMinSize"`
	UmaResolutionStatus          string       `json:"umaResolutionStatus"`
	CurationOrder                int          `json:"curationOrder"`
	VolumeNum                    float64      `json:"volumeNum"`
	LiquidityNum                 float64      `json:"liquidityNum"`
	EndDateIso                   string       `json:"endDateIso"`
	StartDateIso                 string       `json:"startDateIso"`
	UmaEndDateIso                string       `json:"umaEndDateIso"`
	HasReviewedDates             bool         `json:"hasReviewedDates"`
	ReadyForCron                 bool         `json:"readyForCron"`
	CommentsEnabled              bool         `json:"commentsEnabled"`
	Volume24Hr                   int          `json:"volume24hr"`
	Volume1Wk                    int          `json:"volume1wk"`
	Volume1Mo                    int          `json:"volume1mo"`
	Volume1Yr                    int          `json:"volume1yr"`
	GameStartTime                string       `json:"gameStartTime"`
	SecondsDelay                 int          `json:"secondsDelay"`
	ClobTokenIds                 string       `json:"clobTokenIds"`
	DisqusThread                 string       `json:"disqusThread"`
	ShortOutcomes                string       `json:"shortOutcomes"`
	TeamAID                      string       `json:"teamAID"`
	TeamBID                      string       `json:"teamBID"`
	UmaBond                      string       `json:"umaBond"`
	UmaReward                    string       `json:"umaReward"`
	FpmmLive                     bool         `json:"fpmmLive"`
	Volume24HrAmm                int          `json:"volume24hrAmm"`
	Volume1WkAmm                 int          `json:"volume1wkAmm"`
	Volume1MoAmm                 int          `json:"volume1moAmm"`
	Volume1YrAmm                 int          `json:"volume1yrAmm"`
	Volume24HrClob               int          `json:"volume24hrClob"`
	Volume1WkClob                int          `json:"volume1wkClob"`
	Volume1MoClob                int          `json:"volume1moClob"`
	Volume1YrClob                int          `json:"volume1yrClob"`
	VolumeAmm                    float64      `json:"volumeAmm"`
	VolumeClob                   float64      `json:"volumeClob"`
	LiquidityAmm                 float64      `json:"liquidityAmm"`
	LiquidityClob                float64      `json:"liquidityClob"`
	MakerBaseFee                 int          `json:"makerBaseFee"`
	TakerBaseFee                 int          `json:"takerBaseFee"`
	CustomLiveness               int          `json:"customLiveness"`
	AcceptingOrders              bool         `json:"acceptingOrders"`
	NotificationsEnabled         bool         `json:"notificationsEnabled"`
	Score                        int          `json:"score"`
	Creator                      string       `json:"creator"`
	Ready                        bool         `json:"ready"`
	Funded                       bool         `json:"funded"`
	PastSlugs                    string       `json:"pastSlugs"`
	ReadyTimestamp               time.Time    `json:"readyTimestamp"`
	FundedTimestamp              time.Time    `json:"fundedTimestamp"`
	AcceptingOrdersTimestamp     time.Time    `json:"acceptingOrdersTimestamp"`
	Competitive                  int          `json:"competitive"`
	RewardsMinSize               float64      `json:"rewardsMinSize"`
	RewardsMaxSpread             float64      `json:"rewardsMaxSpread"`
	Spread                       float64      `json:"spread"`
	AutomaticallyResolved        bool         `json:"automaticallyResolved"`
	OneDayPriceChange            float64      `json:"oneDayPriceChange"`
	OneHourPriceChange           float64      `json:"oneHourPriceChange"`
	OneWeekPriceChange           float64      `json:"oneWeekPriceChange"`
	OneMonthPriceChange          float64      `json:"oneMonthPriceChange"`
	OneYearPriceChange           float64      `json:"oneYearPriceChange"`
	LastTradePrice               float64      `json:"lastTradePrice"`
	BestBid                      float64      `json:"bestBid"`
	BestAsk                      float64      `json:"bestAsk"`
	AutomaticallyActive          bool         `json:"automaticallyActive"`
	ClearBookOnStart             bool         `json:"clearBookOnStart"`
	ChartColor                   string       `json:"chartColor"`
	SeriesColor                  string       `json:"seriesColor"`
	ShowGmpSeries                bool         `json:"showGmpSeries"`
	ShowGmpOutcome               bool         `json:"showGmpOutcome"`
	ManualActivation             bool         `json:"manualActivation"`
	NegRiskOther                 bool         `json:"negRiskOther"`
	GameID                       string       `json:"gameId"`
	GroupItemRange               string       `json:"groupItemRange"`
	SportsMarketType             string       `json:"sportsMarketType"`
	Line                         int          `json:"line"`
	UmaResolutionStatuses        string       `json:"umaResolutionStatuses"`
	PendingDeployment            bool         `json:"pendingDeployment"`
	Deploying                    bool         `json:"deploying"`
	DeployingTimestamp           time.Time    `json:"deployingTimestamp"`
	ScheduledDeploymentTimestamp time.Time    `json:"scheduledDeploymentTimestamp"`
	RfqEnabled                   bool         `json:"rfqEnabled"`
	EventStartTime               time.Time    `json:"eventStartTime"`
	Events                       []GammaEvent `json:"events"`
}

// DataAPITrade represents a trade from Data API
type DataAPITrade struct {
	ProxyWallet           string  `json:"proxyWallet"`
	Side                  string  `json:"side"`
	Asset                 string  `json:"asset"`
	ConditionID           string  `json:"conditionId"`
	Size                  float64 `json:"size"`
	Price                 float64 `json:"price"`
	Timestamp             int     `json:"timestamp"`
	Title                 string  `json:"title"`
	Slug                  string  `json:"slug"`
	Icon                  string  `json:"icon"`
	EventSlug             string  `json:"eventSlug"`
	Outcome               string  `json:"outcome"`
	OutcomeIndex          int     `json:"outcomeIndex"`
	Name                  string  `json:"name"`
	Pseudonym             string  `json:"pseudonym"`
	Bio                   string  `json:"bio"`
	ProfileImage          string  `json:"profileImage"`
	ProfileImageOptimized string  `json:"profileImageOptimized"`
	TransactionHash       string  `json:"transactionHash"`
}

// DataAPIResponse represents the response from Data API
type DataAPIResponse struct {
	Data  []DataAPITrade `json:"data"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

// SubgraphResolution represents resolution data from subgraph
type SubgraphResolution struct {
	ConditionID string `json:"conditionId"`
	Resolved    bool   `json:"resolved"`
	Outcome     string `json:"outcome"`
}

// Configuration represents application configuration
type Config struct {
	SupabaseURL           string
	SupabaseAnonKey       string
	SupabaseServiceKey    string
	DBHost                string
	DBPort                string
	DBUser                string
	DBPassword            string
	DBName                string
	PolymarketDataAPIURL  string
	PolymarketGammaAPIURL string
	PolymarketSubgraphURL string
	PollInterval          string
	BatchSize             int
}

// MarketSnapshot represents real-time market data for monitoring
type MarketSnapshot struct {
	ID          int64     `json:"id" db:"id"`
	ConditionID string    `json:"condition_id" db:"condition_id"`
	EventSlug   string    `json:"event_slug" db:"event_slug"`
	MarketSlug  string    `json:"market_slug" db:"market_slug"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	Icon        string    `json:"icon" db:"icon"`
	Image       string    `json:"image" db:"image"`
	YesPrice    float64   `json:"yes_price" db:"yes_price"`
	NoPrice     float64   `json:"no_price" db:"no_price"`
	Volume24h   float64   `json:"volume_24h" db:"volume_24h"`
	Liquidity   float64   `json:"liquidity" db:"liquidity"`
	Active      bool      `json:"active" db:"active"`
	Closed      bool      `json:"closed" db:"closed"`
	Resolved    bool      `json:"resolved" db:"resolved"`
	LastUpdated time.Time `json:"last_updated" db:"last_updated"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}
