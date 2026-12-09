package mio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	taskdto "github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

type TaskAdaptor struct {
	taskcommon.BaseBilling
}

func (a *TaskAdaptor) Init(_ *relaycommon.RelayInfo) {}

func (a *TaskAdaptor) ValidateRequestAndSetAction(c *gin.Context, info *relaycommon.RelayInfo) *taskdto.TaskError {
	return relaycommon.ValidateBasicTaskRequest(c, info, constant.TaskActionGenerate)
}

func (a *TaskAdaptor) BuildRequestURL(info *relaycommon.RelayInfo) (string, error) {
	return fmt.Sprintf("%s/vendors/%s/v1/generation", info.ChannelBaseUrl, info.OriginModelName), nil
}

func (a *TaskAdaptor) BuildRequestHeader(_ *gin.Context, req *http.Request, info *relaycommon.RelayInfo) error {
	req.Header.Set("Authorization", "Bearer "+info.ApiKey)
	req.Header.Set("Content-Type", "application/json")
	return nil
}

func (a *TaskAdaptor) BuildRequestBody(c *gin.Context, info *relaycommon.RelayInfo) (io.Reader, error) {
	taskReq, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil, err
	}
	mioRequest, err := a.toMioRequest(taskReq)
	if err != nil {
		return nil, err
	}
	bodyBytes, err := common.Marshal(mioRequest)
	if err != nil {
		return nil, errors.Wrap(err, "marshal_ali_request_failed")
	}
	return bytes.NewReader(bodyBytes), nil
}

func (a *TaskAdaptor) EstimateBilling(c *gin.Context, info *relaycommon.RelayInfo) map[string]float64 {
	taskReq, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil
	}
	mioRequest, err := a.toMioRequest(taskReq)
	if err != nil {
		return nil
	}
	payload := mioRequest.Input.Payload
	resolution := strings.ToUpper(payload.Resolution)
	duration := *payload.Duration

	otherRatios := map[string]float64{
		"seconds": float64(duration),
	}

	if resolutionRatios, ok := mioResolutionPriceRatio[info.OriginModelName]; ok {
		if ratio, exists := resolutionRatios[resolution]; exists {
			otherRatios["resolution"] = ratio
		}
	}
	return otherRatios
}

func (a *TaskAdaptor) toMioRequest(taskReq relaycommon.TaskSubmitReq) (*Request, error) {
	var req = Request{Model: taskReq.Model}
	if err := taskcommon.UnmarshalMetadata(taskReq.Metadata, &req); err != nil {
		return nil, errors.Wrap(err, "unmarshal_ali_request_failed")
	}
	payload := req.Input.Payload
	if payload.Duration == nil || *payload.Duration == 0 {
		duration := 5
		req.Input.Payload.Duration = &duration
	}
	if payload.Resolution == "" {
		req.Input.Payload.Resolution = modelDefaultResolution[taskReq.Model]
	}
	req.Input.Payload.Resolution = strings.ToUpper(req.Input.Payload.Resolution)
	if payload.Ratio == "" {
		req.Input.Payload.Ratio = "adaptive"
	}
	return &req, nil
}

func (a *TaskAdaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, body io.Reader) (*http.Response, error) {
	return channel.DoTaskApiRequest(a, c, info, body)
}

func (a *TaskAdaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (taskID string, taskData []byte, taskErr *taskdto.TaskError) {
	mioBody, err := io.ReadAll(resp.Body)
	if err != nil {
		taskErr = service.TaskErrorWrapper(err, "read_response_body_failed", http.StatusInternalServerError)
		return
	}
	_ = resp.Body.Close()
	// 解析阿里响应
	mioResponse, err := a.ToMioResponse(mioBody)
	if err != nil {
		taskErr = service.TaskErrorWrapper(errors.Wrapf(err, "body: %s", mioBody), "unmarshal_response_body_failed", http.StatusInternalServerError)
		return
	}
	// 检查错误
	if mioResponse.Code != "200" {
		taskErr = service.TaskErrorWrapper(fmt.Errorf("%s", mioResponse.Message), "ali_api_error", resp.StatusCode)
		return
	}
	taskId := mioResponse.Output.TaskId
	mioResponse.Output.TaskId = info.PublicTaskID
	c.JSON(http.StatusOK, mioResponse)
	return taskId, mioBody, nil
}

func (a *TaskAdaptor) FetchTask(baseUrl, key string, body map[string]any, proxy string) (*http.Response, error) {
	taskID, ok := body["task_id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid task_id")
	}
	m, ok := body["model"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid model")
	}
	uri := fmt.Sprintf("%s/vendors/%s/v1/generation/%s", baseUrl, m, taskID)

	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+key)

	client, err := service.GetHttpClientWithProxy(proxy)
	if err != nil {
		return nil, fmt.Errorf("new proxy http client failed: %w", err)
	}
	return client.Do(req)
}

func (a *TaskAdaptor) ParseTaskResult(body []byte) (*relaycommon.TaskInfo, error) {
	mioResponse, err := a.ToMioResponse(body)
	if err != nil {
		return nil, err
	}

	taskResult := &relaycommon.TaskInfo{TaskID: mioResponse.Output.TaskId}
	switch mioResponse.Output.TaskStatus {
	case "PENDING":
		taskResult.Status = model.TaskStatusQueued
	case "RUNNING":
		taskResult.Status = model.TaskStatusInProgress
	case "SUCCEEDED":
		if videoUrl := mioResponse.Output.VideoUrl; len(videoUrl) > 0 {
			taskResult.Url = videoUrl[0]
		}
		taskResult.Status = model.TaskStatusSuccess
	case "FAILED", "CANCELED":
		taskResult.Status = model.TaskStatusFailure
		taskResult.Reason = mioResponse.Message
	default:
		taskResult.Status = model.TaskStatusQueued
	}
	return taskResult, nil
}

func (a *TaskAdaptor) ConvertToMioVideo(originTask *model.Task) ([]byte, error) {
	var mr = Response{
		Message: "Success",
		Code:    "200",
	}
	if err := json.Unmarshal(originTask.Data, &mr); err != nil {
		return nil, err
	}
	mr.Output.TaskId = originTask.TaskID
	if mr.Output.TaskStatus == "" {
		mr.Output.TaskStatus = "PENDING"
	}
	return json.Marshal(mr)
}

func (a *TaskAdaptor) ConvertToOpenAIVideo(task *model.Task) ([]byte, error) {
	var mioResponse Response
	if err := common.Unmarshal(task.Data, &mioResponse); err != nil {
		return nil, errors.Wrap(err, "unmarshal ali response failed")
	}

	openAIResp := dto.NewOpenAIVideo()
	openAIResp.ID = task.TaskID
	openAIResp.Status = string(task.Status)
	openAIResp.Model = task.Properties.OriginModelName
	openAIResp.SetProgressStr(task.Progress)
	openAIResp.CreatedAt = task.CreatedAt
	openAIResp.CompletedAt = task.UpdatedAt

	// 设置视频URL（核心字段）
	openAIResp.SetMetadata("url", task.GetResultURL())

	// 错误处理
	if mioResponse.Code != "200" {
		openAIResp.Error = &dto.OpenAIVideoError{
			Code:    mioResponse.Code,
			Message: mioResponse.Message,
		}
	}
	return common.Marshal(openAIResp)
}

func (a *TaskAdaptor) ToMioResponse(responseBody []byte) (*Response, error) {
	var resp Response
	err := common.Unmarshal(responseBody, &resp)
	return &resp, err
}

func (a *TaskAdaptor) GetModelList() []string {
	return []string{}
}

func (a *TaskAdaptor) GetChannelName() string {
	return "miorouter"
}
