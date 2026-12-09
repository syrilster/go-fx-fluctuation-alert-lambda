package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type ClientInterface interface {
	GetExchangeRate(ctx context.Context, request Request) (float32, error)
}

func NewClient(endpoint string, h HttpClient, appID string) *Client {
	return &Client{
		URL:        endpoint,
		HttpClient: h,
		AppID:      appID,
	}
}

type Client struct {
	URL        string
	HttpClient HttpClient
	AppID      string
}

func (c *Client) GetExchangeRate(ctx context.Context, request Request) (float32, error) {

	defaultResp := float32(0)
	httpRequest, err := http.NewRequest(http.MethodGet, c.buildCurrencyExchangeEndpoint(), nil)
	if err != nil {
		return defaultResp, err
	}

	resp, err := c.HttpClient.Do(httpRequest)
	if err != nil {
		return defaultResp, err
	}

	defer func() {
		if err = resp.Body.Close(); err != nil {
			fmt.Println("Error when closing:", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return defaultResp, fmt.Errorf("currency exchange service returned status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return defaultResp, err
	}

	r := &Response{}
	if err := json.Unmarshal(body, r); err != nil {
		return defaultResp, err
	}

	response, err := unMarshallExchangeRate(r, request)
	if err != nil {
		return defaultResp, err
	}
	return response, nil
}

func unMarshallExchangeRate(resp *Response, req Request) (float32, error) {
	var fromCurrency = req.FromCurrency
	var toCurrency = req.ToCurrency

	if strings.EqualFold(fromCurrency, "USD") {
		return getRateForCurrency(resp.Rates, toCurrency)
	}

	usdToFromCurrency, err := getRateForCurrency(resp.Rates, fromCurrency)
	if err != nil {
		return 0, err
	}
	if strings.EqualFold(toCurrency, "USD") {
		return float32(1) / usdToFromCurrency, nil
	}

	// FromCurrency to USD and then USD to toCurrency
	exchangeRate, err := getRateForCurrency(resp.Rates, toCurrency)
	if err != nil {
		return 0, err
	}
	toCurrencyToUSD := float32(1) / exchangeRate
	foreignCurrencyFactor := float32(1) / usdToFromCurrency
	return foreignCurrencyFactor / toCurrencyToUSD, nil
}

// getRateForCurrency returns the USD-based rate for currency. A missing, non-numeric
// or non-positive rate is an error: treating it as 0 would produce a false alert.
func getRateForCurrency(rates map[string]any, currency string) (float32, error) {
	for key, rate := range rates {
		if strings.EqualFold(key, currency) {
			value, ok := rate.(float64)
			if !ok || value <= 0 {
				return 0, fmt.Errorf("invalid exchange rate for currency %q: %v", currency, rate)
			}
			return float32(value), nil
		}
	}
	return 0, fmt.Errorf("exchange rate not found for currency %q", currency)
}

func (c *Client) buildCurrencyExchangeEndpoint() (endpoint string) {
	return c.URL + "?app_id=" + c.AppID
}
