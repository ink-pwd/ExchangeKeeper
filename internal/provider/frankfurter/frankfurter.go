package frankfurter

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type FrankfurterResponse struct {
	Amount float64            `json:"amount"`
	Base   string             `json:"base"`
	Date   string             `json:"date"`
	Rates  map[string]float64 `json:"rates"`
}

type FrankfurterProvider struct {
	client *http.Client
}

func NewFrankfurterProvider() *FrankfurterProvider {
	return &FrankfurterProvider{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (f *FrankfurterProvider) GetRate(from, to string) (float64, error) {
	var (
		err    error
		url    string
		resp   *http.Response
		result FrankfurterResponse
		rate   float64
		exists bool
	)
	url = fmt.Sprintf("https://api.frankfurter.dev/v1/latest?from=%s&to=%s", from, to)
	resp, err = f.client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, errors.New("provider returned non-200 status code")
	}

	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	rate, exists = result.Rates[to]

	if !exists {
		return 0, errors.New("target currency rate not found in provider response")
	}

	return rate, nil
}
