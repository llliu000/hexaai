package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

func MioRequestConvert() gin.HandlerFunc {
	return func(c *gin.Context) {
		model := c.Param("model")
		vendor := c.Param("vendor")
		if model == "" || vendor == "" {
			abortWithOpenAiMessage(c, http.StatusBadRequest, "model parameter is required")
			return
		}
		model = fmt.Sprintf("%s/%s", vendor, model)

		c.Request.URL.Path = "/v1/video/generations"

		var originalReq map[string]any
		if err := json.NewDecoder(c.Request.Body).Decode(&originalReq); err != nil {
			c.Next()
			return
		}

		unifiedReq := map[string]any{
			"model":    originalReq["model"],
			"metadata": originalReq,
			"prompt":   "mio",
		}

		jsonData, err := json.Marshal(unifiedReq)
		if err != nil {
			c.Next()
			return
		}

		// Update request body
		c.Request.Body = io.NopCloser(bytes.NewBuffer(jsonData))

		c.Next()
	}
}
