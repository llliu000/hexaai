package mule

import (
	"strings"
	"time"
)

const (
	ChannelName = "mulerouter"
)

// muleResolutionPriceRatio stores each model's resolution price relative to
// its 1080p price. The model price configured in the channel is the 1080p
// price, so the ratio can be applied independently of the requested duration.
// Prices are from the MuleRouter Wan 3.0 Video model pages.
var muleResolutionPriceRatio = map[string]map[string]float64{
	"berry-1.0": {
		"480p":  1,
		"720p":  0.100 / 0.05,
		"1080p": 0.2 / 0.05,
	},
	"berry-1.0-pro": {
		"1080p": 1,
		"2k":    0.2 / 0.18,
		"4k":    0.23 / 0.18,
	},
	"berry-1.0-turbo": {
		"480p":  1,
		"720p":  0.14 / 0.068,
		"1080p": 0.28 / 0.068,
	},
	"berry-1.0-pro-turbo": {
		"1080p": 1,
		"2k":    0.28 / 0.26,
		"4k":    0.31 / 0.26,
	},
	// happywan
	"strawberry-1.0": {
		"480p":  1,
		"720p":  0.106 / 0.053,
		"1080p": 0.212 / 0.053,
	},
	"strawberry-1.0-pro": {
		"1080p": 1,
		"2k":    0.212 / 0.1908,
		"4k":    0.2438 / 0.1908,
	},
	"strawberry-1.0-turbo": {
		"480p":  1,
		"720p":  0.1484 / 0.07208,
		"1080p": 0.2968 / 0.07208,
	},
	"strawberry-1.0-pro-turbo": {
		"1080p": 1,
		"2k":    0.2968 / 0.2756,
		"4k":    0.3286 / 0.2756,
	},
}

var modelMapping = map[string]string{
	"berry-1.0":           "mtree/Berry1.0",
	"berry-1.0-pro":       "mtree/Berry1.0_HD",
	"berry-1.0-turbo":     "mtree/Berry1.0_Turbo",
	"berry-1.0-pro-turbo": "mtree/Berry1.0_HD_Turbo",

	"strawberry-1.0":           "mtree/StrawBerry1.0",
	"strawberry-1.0-pro":       "mtree/StrawBerry1.0_HD",
	"strawberry-1.0-turbo":     "mtree/StrawBerry1.0_Turbo",
	"strawberry-1.0-pro-turbo": "mtree/StrawBerry1.0_HD_Turbo",
}

func getModel(model string) string {
	model = strings.ToLower(model)
	model = modelMapping[model]
	return model
}

type MuleRequest struct {
	Prompt          string   `json:"prompt,omitempty"`
	FirstFrame      string   `json:"first_frame,omitempty"`
	LastFrame       string   `json:"last_frame,omitempty"`
	ReferenceImages []string `json:"reference_images,omitempty"`
	ReferenceVideos []string `json:"reference_videos,omitempty"`
	ReferenceAudios []string `json:"reference_audios,omitempty"`
	File            string   `json:"file,omitempty"`
	Link            string   `json:"link,omitempty"`
	Resolution      string   `json:"resolution,omitempty"`
	Ratio           string   `json:"ratio,omitempty"`
	Duration        int      `json:"duration,omitempty"`
	Audio           *bool    `json:"audio,omitempty"`
	Seed            int      `json:"seed,omitempty,omitempty"`
	PromptExtend    *bool    `json:"prompt_extend,omitempty"`
}

func (m *MuleRequest) ToMioRequest(model string) *MioRequest {
	var moderation = true
	var medias []mediaInput
	if m.FirstFrame != "" {
		medias = append(medias, mediaInput{
			Type: "first_frame",
			URL:  m.FirstFrame,
		})
	}
	if m.LastFrame != "" {
		medias = append(medias, mediaInput{
			Type: "last_frame",
			URL:  m.LastFrame,
		})
	}
	for _, image := range m.ReferenceImages {
		medias = append(medias, mediaInput{
			Type: "reference_image",
			URL:  image,
		})
	}
	for _, video := range m.ReferenceVideos {
		medias = append(medias, mediaInput{
			Type: "reference_video",
			URL:  video,
		})
	}
	for _, audio := range m.ReferenceAudios {
		medias = append(medias, mediaInput{
			Type: "reference_audio",
			URL:  audio,
		})
	}
	if m.File != "" {
		medias = append(medias, mediaInput{
			Type: "file",
			URL:  m.File,
		})
	}
	if m.Link != "" {
		medias = append(medias, mediaInput{
			Type: "link",
			URL:  m.Link,
		})
	}

	var mr MioRequest
	mr.Input.Payload.DisableContentModeration = &moderation
	mr.Input.Payload.PromptExtend = m.PromptExtend
	mr.Input.Payload.Resolution = m.Resolution
	mr.Input.Payload.Duration = &m.Duration
	mr.Input.Payload.Prompt = m.Prompt
	mr.Input.Payload.Audio = m.Audio
	mr.Input.Payload.Ratio = m.Ratio
	mr.Input.Payload.Seed = &m.Seed
	mr.Input.Payload.Media = medias
	mr.Model = getModel(model)
	return &mr
}

type MuleResponse struct {
	Status    int    `json:"status,omitempty"`
	Title     string `json:"title,omitempty"`
	Detail    string `json:"detail,omitempty"`
	Instance  string `json:"instance,omitempty"`
	ErrorCode int    `json:"error_code,omitempty"`
	TaskInfo  struct {
		Id        string    `json:"id"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Error     struct {
			Code   int    `json:"code,omitempty"`
			Title  string `json:"title,omitempty"`
			Detail string `json:"detail,omitempty"`
		} `json:"error"`
	} `json:"task_info"`
	Videos []string `json:"videos,omitempty"`
}

type MioRequest struct {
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

type MioResponse struct {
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

func (r *MioResponse) ToMuleResponse() MuleResponse {
	var mr MuleResponse
	mr.TaskInfo.Id = r.Output.TaskId
	mr.TaskInfo.CreatedAt = time.Now()
	mr.TaskInfo.UpdatedAt = time.Now()
	mr.TaskInfo.Error.Code = mr.Status
	mr.TaskInfo.Error.Title = r.Output.Code
	mr.TaskInfo.Error.Detail = r.Output.Message
	mr.Videos = r.Output.VideoUrl
	switch r.Output.TaskStatus {

	}
	switch r.Output.TaskStatus {
	case "PENDING":
		mr.TaskInfo.Status = "pending"
	case "RUNNING":
		mr.TaskInfo.Status = "processing"
	case "SUCCEEDED":
		mr.TaskInfo.Status = "completed"
	case "FAILED":
		mr.TaskInfo.Status = "failed"
	default:
		mr.TaskInfo.Status = "pending"
	}
	return mr
}
