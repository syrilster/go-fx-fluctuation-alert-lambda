package exchange

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockClient struct {
	doFn func(*http.Request) (*http.Response, error)
}

func (m *mockClient) Do(req *http.Request) (resp *http.Response, err error) {
	return m.doFn(req)
}

func TestGetExchangeRate(t *testing.T) {
	m := mockClient{}
	c := NewClient("", &m, "")

	t.Run("Failed to send request", func(t *testing.T) {
		m.doFn = func(request *http.Request) (response *http.Response, e error) {
			return nil, fmt.Errorf("unable to send request")
		}

		_, err := c.GetExchangeRate(context.Background(), Request{
			FromCurrency: "AUD",
			ToCurrency:   "INR",
		})
		assert.EqualError(t, err, "unable to send request")
	})

	t.Run("Request is not successful", func(t *testing.T) {
		m.doFn = func(request *http.Request) (response *http.Response, e error) {
			return &http.Response{
				Status:     "StatusInternalServerError",
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(bytes.NewReader(nil)),
			}, nil
		}

		_, err := c.GetExchangeRate(context.Background(), Request{
			FromCurrency: "AUD",
			ToCurrency:   "INR",
		})
		assert.EqualError(t, err, "currency exchange service returned status: StatusInternalServerError")
	})

	t.Run("Success with empty response", func(t *testing.T) {
		m.doFn = func(request *http.Request) (response *http.Response, e error) {
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       io.NopCloser(bytes.NewReader(nil)),
			}, nil
		}

		resp, err := c.GetExchangeRate(context.Background(), Request{
			FromCurrency: "AUD",
			ToCurrency:   "INR",
		})
		assert.Equal(t, float32(0), resp)
		require.Error(t, err)
	})

	t.Run("SuccessNonUSD", func(t *testing.T) {
		rates := map[string]any{
			"AED": 3.672538,
			"AUD": 1.390866,
			"ALL": 125.716501,
		}

		obj := Response{
			Base:  "USD",
			Rates: rates,
		}
		rJson, _ := json.Marshal(obj)
		m.doFn = func(request *http.Request) (response *http.Response, e error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(rJson)),
			}, nil
		}

		resp, err := c.GetExchangeRate(context.Background(), Request{
			FromCurrency: "AUD",
			ToCurrency:   "AED",
		})
		assert.Equal(t, float32(2.6404686), resp)
		require.NoError(t, err)
	})

	t.Run("SuccessFromCurrencyUSD", func(t *testing.T) {
		rates := map[string]any{
			"AED": 3.672538,
			"AUD": 1.390866,
			"ALL": 125.716501,
			"USD": 1,
		}

		obj := Response{
			Base:  "USD",
			Rates: rates,
		}
		rJson, _ := json.Marshal(obj)
		m.doFn = func(request *http.Request) (response *http.Response, e error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(rJson)),
			}, nil
		}

		resp, err := c.GetExchangeRate(context.Background(), Request{
			FromCurrency: "USD",
			ToCurrency:   "AED",
		})
		assert.Equal(t, float32(3.672538), resp)
		require.NoError(t, err)
	})

	t.Run("SuccessToCurrencyUSD", func(t *testing.T) {
		rates := map[string]any{
			"AED": 3.672538,
			"AUD": 1.390866,
			"ALL": 125.716501,
			"USD": 1,
		}

		obj := Response{
			Base:  "USD",
			Rates: rates,
		}
		rJson, _ := json.Marshal(obj)
		m.doFn = func(request *http.Request) (response *http.Response, e error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(rJson)),
			}, nil
		}

		resp, err := c.GetExchangeRate(context.Background(), Request{
			FromCurrency: "AED",
			ToCurrency:   "USD",
		})
		assert.Equal(t, float32(0.27229124), resp)
		require.NoError(t, err)
	})
}

// A rate that is missing, null or zero must be an error. Otherwise the conversion
// yields 0 or +Inf, which trips the LOW/HIGH bounds and sends a false alert.
func TestGetExchangeRateInvalidRates(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		request Request
	}{
		{
			name:    "from USD, to-currency missing",
			body:    `{"base":"USD","rates":{"AED":3.67}}`,
			request: Request{FromCurrency: "USD", ToCurrency: "INR"},
		},
		{
			name:    "to USD, from-currency missing",
			body:    `{"base":"USD","rates":{"AUD":1.39}}`,
			request: Request{FromCurrency: "AED", ToCurrency: "USD"},
		},
		{
			name:    "cross rate, to-currency missing",
			body:    `{"base":"USD","rates":{"AUD":1.39}}`,
			request: Request{FromCurrency: "AUD", ToCurrency: "INR"},
		},
		{
			name:    "cross rate, from-currency missing",
			body:    `{"base":"USD","rates":{"INR":83.1}}`,
			request: Request{FromCurrency: "AUD", ToCurrency: "INR"},
		},
		{
			name:    "rate is null",
			body:    `{"base":"USD","rates":{"INR":null}}`,
			request: Request{FromCurrency: "USD", ToCurrency: "INR"},
		},
		{
			name:    "rate is not a number",
			body:    `{"base":"USD","rates":{"INR":"83.1"}}`,
			request: Request{FromCurrency: "USD", ToCurrency: "INR"},
		},
		{
			name:    "rate is zero",
			body:    `{"base":"USD","rates":{"AED":0}}`,
			request: Request{FromCurrency: "AED", ToCurrency: "USD"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockClient{doFn: func(*http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader([]byte(tt.body))),
				}, nil
			}}
			c := NewClient("", m, "")

			var resp float32
			var err error
			require.NotPanics(t, func() {
				resp, err = c.GetExchangeRate(context.Background(), tt.request)
			})
			require.Error(t, err)
			assert.Equal(t, float32(0), resp)
		})
	}
}
