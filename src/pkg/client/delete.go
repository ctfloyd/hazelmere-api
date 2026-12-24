package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/ctfloyd/hazelmere-commons/pkg/hz_api"
)

var deleteHttpClient = &http.Client{Timeout: 30 * time.Second}

func deleteWithHeaders(url string, headers map[string]string, errorMap map[string]error, response any) error {
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return errors.Join(ErrHazelmereClient, err)
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	res, err := deleteHttpClient.Do(req)
	if err != nil {
		return errors.Join(ErrHazelmereClient, err)
	}
	defer res.Body.Close()

	if res.StatusCode >= 200 && res.StatusCode <= 299 {
		if response == nil {
			return nil
		}
		return json.NewDecoder(res.Body).Decode(response)
	}

	var errorResponse hz_api.ErrorResponse
	if err := json.NewDecoder(res.Body).Decode(&errorResponse); err != nil {
		return errors.Join(ErrHazelmereClient, err)
	}

	if mapped, ok := errorMap[errorResponse.Code]; ok {
		return errors.Join(mapped, errors.New(errorResponse.Message))
	}

	return errors.Join(ErrHazelmereClient, fmt.Errorf("[%s] - %s", errorResponse.Code, errorResponse.Message))
}
