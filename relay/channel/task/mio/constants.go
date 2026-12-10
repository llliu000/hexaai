package mio

type Request struct {
	Model string `json:"model"`
	Input struct {
		Payload struct {
			Prompt                   string       `json:"prompt,omitempty"`
			Media                    []mediaInput `json:"media,omitempty"`
			Resolution               string       `json:"resolution"`
			Ratio                    string       `json:"ratio,omitempty"`
			Duration                 *int         `json:"duration"`
			Audio                    *bool        `json:"audio,omitempty"`
			Seed                     *int         `json:"seed,omitempty"`
			Watermark                *bool        `json:"watermark,omitempty"`
			PromptExtend             *bool        `json:"prompt_extend,omitempty"`
			PromptExtendPro          *bool        `json:"prompt_extend_pro,omitempty"`
			DisableContentModeration *bool        `json:"disable_content_moderation,omitempty"`
		} `json:"payload"`
	} `json:"input"`
}

type mediaInput struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type Response struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestId string `json:"request_id"`
	Output    struct {
		Code       string   `json:"code,omitempty"`
		Message    string   `json:"message,omitempty"`
		TaskId     string   `json:"task_id,omitempty"`
		TaskStatus string   `json:"task_status,omitempty"`
		VideoUrl   []string `json:"video_url,omitempty"`
	} `json:"output"`
	Usage *struct {
		Duration            int    `json:"duration,omitempty"`
		InputVideoDuration  int    `json:"input_video_duration,omitempty"`
		OutputVideoDuration int    `json:"output_video_duration,omitempty"`
		Resolution          string `json:"resolution,omitempty"`
	} `json:"usage,omitempty"`
}

type VideoModel struct {
	DefaultResolution string
	USDPerSecond      map[string]float64
}

var mioResolutionPriceRatio = map[string]map[string]float64{
	"mtree/Berry1.0": {
		"480P":  1,
		"720P":  0.10 / 0.05,
		"1080P": 0.20 / 0.05,
	},
	"mtree/Berry1.0_Turbo": {
		"480P":  1,
		"720P":  0.14 / 0.068,
		"1080P": 0.28 / 0.068,
	},
	"mtree/Berry1.0_SD": {
		"720P":  1,
		"1080P": 0.07 / 0.06,
		"2K":    0.075 / 0.06,
		"4K":    0.1 / 0.06,
	},
	"mtree/Berry1.0_SD_Turbo": {
		"720P":  1,
		"1080P": 0.085 / 0.075,
		"2K":    0.1 / 0.075,
		"4K":    0.12 / 0.075,
	},
	"mtree/Berry1.0_HD": {
		"1080P": 1,
		"2K":    0.13 / 0.12,
		"4K":    0.15 / 0.12,
	},
	"mtree/Berry1.0_HD_Turbo": {
		"1080P": 1,
		"2K":    0.15 / 0.14,
		"4K":    0.17 / 0.14,
	},
	"mtree/Berry1.0_FHD": {
		"2K": 1,
		"4K": 0.25 / 0.23,
	},
	"mtree/Berry1.0_FHD_Turbo": {
		"2K": 1,
		"4K": 0.3 / 0.28,
	},

	"mtree/Strawberry1.0": {
		"480P":  1,
		"720P":  0.106 / 0.053,
		"1080P": 0.212 / 0.053,
	},
	"mtree/Strawberry1.0_Turbo": {
		"480P":  1,
		"720P":  0.1484 / 0.07208,
		"1080P": 0.2968 / 0.07208,
	},
	"mtree/Strawberry1.0_SD": {
		"720P":  1,
		"1080P": 0.0742 / 0.0636,
		"2K":    0.0795 / 0.0636,
		"4K":    0.106 / 0.0636,
	},
	"mtree/Strawberry1.0_SD_Turbo": {
		"720P":  1,
		"1080P": 0.0901 / 0.0795,
		"2K":    0.106 / 0.0795,
		"4K":    0.1272 / 0.0795,
	},
	"mtree/Strawberry1.0_HD": {
		"1080P": 1,
		"2K":    0.1378 / 0.1272,
		"4K":    0.159 / 0.1272,
	},
	"mtree/Strawberry1.0_HD_Turbo": {
		"1080P": 1,
		"2K":    0.159 / 0.1484,
		"4K":    0.1802 / 0.1484,
	},
	"mtree/Strawberry1.0_FHD": {
		"2K": 1,
		"4K": 0.265 / 0.2438,
	},
	"mtree/Strawberry1.0_FHD_Turbo": {
		"2K": 1,
		"4K": 0.318 / 0.2968,
	},
}

var modelDefaultResolution = map[string]string{
	"mtree/Berry1.0":           "720P",
	"mtree/Berry1.0_Turbo":     "1080P",
	"mtree/Berry1.0_SD":        "1080P",
	"mtree/Berry1.0_SD_Turbo":  "1080P",
	"mtree/Berry1.0_HD":        "1080P",
	"mtree/Berry1.0_HD_Turbo":  "1080P",
	"mtree/Berry1.0_FHD":       "2K",
	"mtree/Berry1.0_FHD_Turbo": "2K",

	"mtree/Strawberry1.0":           "720P",
	"mtree/Strawberry1.0_Turbo":     "1080P",
	"mtree/Strawberry1.0_SD":        "1080P",
	"mtree/Strawberry1.0_SD_Turbo":  "1080P",
	"mtree/Strawberry1.0_HD":        "1080P",
	"mtree/Strawberry1.0_HD_Turbo":  "1080P",
	"mtree/Strawberry1.0_FHD":       "2K",
	"mtree/Strawberry1.0_FHD_Turbo": "2K",
}
