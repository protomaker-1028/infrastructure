package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {

	downloadLink := "https://cctv-ai-uat.varadise.cloud/api/recording/recording.mp4?key=WdnH6u718C/91d0f95d-ce41-41b8-8d4c-cae08b773151.mp4&token=eyJrZXkiOiAiOTFkMGY5NWQtY2U0MS00MWI4LThkNGMtY2FlMDhiNzczMTUxIiwgImV4cCI6IDE3NTgwOTM2MDl9ubGYG-qLZ3s8WwftG4vgINdlKzHGo1ntkT-2ykqqRSM="
	req, _ := http.NewRequest("GET", downloadLink, nil)
	req.Header.Add("Accept", "video/mp4")
	httpClient := &http.Client{
		Timeout: time.Second * 10,
	}
	downloadResp, downloadErr := httpClient.Do(req)
	if downloadErr != nil {
		fmt.Println("failed to download video content with error")
		return
	} else {

		// while content is not valid video content type
		// it means the response is not valid
		// return error

		fmt.Printf("download response content type, %s", downloadResp.Header)
		// logger.Warn("failed to download playback from VE since the response content type is not mp4",
		// zap.String("downloadLink", downloadLink), zap.Any("headers", downloadResp.Header))
		return
	}
}
