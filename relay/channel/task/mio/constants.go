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
		"720P":  0.05 / 0.025,
		"1080P": 0.10 / 0.025,
	},
	"mtree/Berry1.0_Turbo": {
		"480P":  1,
		"720P":  0.084 / 0.0408,
		"1080P": 0.168 / 0.0408,
	},
	"mtree/Berry1.0_SD": {
		"720P":  1,
		"1080P": 0.035 / 0.03,
		"2K":    0.0375 / 0.03,
		"4K":    0.05 / 0.03,
	},
	"mtree/Berry1.0_SD_Turbo": {
		"720P":  1,
		"1080P": 0.051 / 0.045,
		"2K":    0.06 / 0.045,
		"4K":    0.072 / 0.045,
	},
	"mtree/Berry1.0_HD": {
		"1080P": 1,
		"2K":    0.065 / 0.06,
		"4K":    0.075 / 0.06,
	},
	"mtree/Berry1.0_HD_Turbo": {
		"1080P": 1,
		"2K":    0.09 / 0.084,
		"4K":    0.102 / 0.084,
	},
	"mtree/Berry1.0_FHD": {
		"2K": 1,
		"4K": 0.125 / 0.115,
	},
	"mtree/Berry1.0_FHD_Turbo": {
		"2K": 1,
		"4K": 0.18 / 0.168,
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
}
