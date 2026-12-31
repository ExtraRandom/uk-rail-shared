package schedule

type Schedule struct {
	ID                       string            `bson:"_id"`
	TrainUID                 string            `bson:"train_uid"`
	Headcode                 string            `bson:"headcode"`
	TOC                      TOCData           `bson:"toc"`
	Schedule                 []ScheduleSegment `bson:"schedule"`
	StartDate                string            `bson:"start_date"`
	EndDate                  string            `bson:"end_date"`
	RunsOvernight            bool              `bson:"runs_overnight"`
	STPIndicator             string            `bson:"stp_indicator"`
	STPDesc                  string            `bson:"stp_desc"`
	DaysRuns                 string            `bson:"days_runs"`
	TrainCategory            TrainCategoryData `bson:"train_category"`
	TrainServiceCode         string            `bson:"train_service_code"`
	PowerType                PowerTypeData     `bson:"power_type"`
	TimingLoad               string            `bson:"timing_load"`
	TimingLoadDesc           string            `bson:"timing_load_desc"`
	Speed                    string            `bson:"speed"`
	OperatingCharacteristics []string          `bson:"operating_characteristics"`
	IsVSTP                   bool              `bson:"is_vstp"`
}

type TOCData struct {
	Name string `bson:"name"`
	Code string `bson:"code"`
}

type TrainCategoryData struct {
	Description string `bson:"description"`
	Category    string `bson:"category"`
	Code        string `bson:"code"`
}

type PowerTypeData struct {
	Description string `bson:"description"`
	Code        string `bson:"code"`
}

type ScheduleSegment struct {
	LocationType         string `bson:"location_type"`
	Tiploc               string `bson:"tiploc"`
	WTTDeparture         string `bson:"wtt_departure"`
	PublicDeparture      string `bson:"public_departure"`
	WTTArrival           string `bson:"wtt_arrival"`
	PublicArrival        string `bson:"public_arrival"`
	WTTPass              string `bson:"wtt_pass"`
	Platform             string `bson:"platform"`
	Line                 string `bson:"line"`
	Path                 string `bson:"path"`
	EngineeringAllowance string `bson:"engineering_allowance"`
	PathingAllowance     string `bson:"pathing_allowance"`
	PerformanceAllowance string `bson:"performance_allowances"`
}
