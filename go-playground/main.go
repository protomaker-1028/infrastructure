package main

import (
	"math"
	"strings"
)

// func main() {

// 	downloadLink := "https://cctv-ai-uat.varadise.cloud/api/recording/recording.mp4?key=WdnH6u718C/91d0f95d-ce41-41b8-8d4c-cae08b773151.mp4&token=eyJrZXkiOiAiOTFkMGY5NWQtY2U0MS00MWI4LThkNGMtY2FlMDhiNzczMTUxIiwgImV4cCI6IDE3NTgwOTM2MDl9ubGYG-qLZ3s8WwftG4vgINdlKzHGo1ntkT-2ykqqRSM="
// 	req, _ := http.NewRequest("GET", downloadLink, nil)
// 	req.Header.Add("Accept", "video/mp4")
// 	httpClient := &http.Client{
// 		Timeout: time.Second * 10,
// 	}
// 	downloadResp, downloadErr := httpClient.Do(req)
// 	if downloadErr != nil {
// 		fmt.Println("failed to download video content with error")
// 		return
// 	} else {

// 		// while content is not valid video content type
// 		// it means the response is not valid
// 		// return error

// 		fmt.Printf("download response content type, %s", downloadResp.Header)
// 		// logger.Warn("failed to download playback from VE since the response content type is not mp4",
// 		// zap.String("downloadLink", downloadLink), zap.Any("headers", downloadResp.Header))
// 		return
// 	}
// }

func PrintX(n int) []string {
	rs := []string{}
	totalLoop := math.Ceil(float64(n) / 2)
	// write your code here
	sideSpace := ""
	middleSpaceMinus := 0
	for x := n; x >= int(totalLoop); x-- {
		// fmt.Println(int(math.Ceil(float64(x) / 2)))

		middleSpace := ""
		middleSpaceCnt := int(math.Ceil(float64(x)/2)) - middleSpaceMinus
		if middleSpaceCnt > 0 {
			middleSpace = strings.Repeat(" ", int(math.Ceil(float64(x)/2))-middleSpaceMinus)
		}

		if x == int(totalLoop) {
			rs = append(rs, sideSpace+"X"+sideSpace)
		} else {
			rs = append(rs, sideSpace+"X"+middleSpace+"X"+sideSpace)
		}

		sideSpace += " "
		middleSpaceMinus += 1
	}
	return rs
}

func main() {
	rs := PrintX(4)
	for _, r := range rs {
		println(r)
	}

	// rs = PrintX(4)
	// for _, r := range rs {
	// 	println(r)
	// }
}
