package curlparser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const curlExample = `curl 'https://community.mattermost.com/api/v4/channels/members/me/view' \
  -H 'accept: */*' \
  -H 'accept-language: en' \
  -H 'cache-control: no-cache' \
  -H 'content-type: application/json' \
  -b 'd3dforms_nonce_key=760586b80ea8ad923789010e50ba0a55; OptanonConsent=isGpcEnabled=0&datestamp=Sat+Mar+28+2026+18%3A38%3A35+GMT%2B0100+(Central+European+Standard+Time)&version=202509.1.0&browserGpcFlag=0&isIABGlobal=false&hosts=&landingPath=NotLandingPage&groups=C0001%3A1%2CC0002%3A0%2CC0003%3A0%2CC0004%3A0&AwaitingReconsent=false; rl_anonymous_id=%2286f8d760-15b5-4b0c-859a-9ecb5d4f4358%22; rl_user_id=%22%22; MMAUTHTOKEN=t3xiuxo47f8iix1hr9fwngquje; MMUSERID=gzk1cm1rfffmfgogeaa9sa7csa; MMCSRF=f6hh84zusigiik3xbm4qsciube; __cf_bm=gdQeBr8LMXCYrpfkTuYH.m.xckQKFGCPhWuMygF5SAU-1774719627.2780588-1.0.1.1-AOk3Mp2LsIiwpzOtBBX9bMl5txNs5DpXMs4r9d2DEhe2mISl.FxRXiA565wZWY1g75vKNw6UbO_UhIbZ8SiN0DT3CSVJTElwvyzb5KCaqv1RMr9AFkDlQzfywcyJOk0S' \
  -H 'origin: https://community.mattermost.com' \
  -H 'pragma: no-cache' \
  -H 'priority: u=1, i' \
  -H 'sec-ch-ua: "Not-A.Brand";v="24", "Chromium";v="146"' \
  -H 'sec-ch-ua-mobile: ?0' \
  -H 'sec-ch-ua-platform: "macOS"' \
  -H 'sec-fetch-dest: empty' \
  -H 'sec-fetch-mode: cors' \
  -H 'sec-fetch-site: same-origin' \
  -H 'user-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36' \
  -H 'x-csrf-token: f6hh84zusigiik3xbm4qsciube' \
  -H 'x-requested-with: XMLHttpRequest' \
  --data-raw '{"channel_id":"mokgq1jj83879qhbymswfahzpo","collapsed_threads_supported":true}'
`

func TestParseCurl(t *testing.T) {
	tests := []struct {
		name            string
		curlCmd         string
		targetURL       string
		expectedCookies map[string]string
		expectedHeaders map[string]string
		expectError     bool
	}{
		{
			name:      "Correct curl",
			curlCmd:   curlExample,
			targetURL: "https://community.mattermost.com",
			expectedCookies: map[string]string{
				"u":       "377shnkt.2s9y6k.1gaxgf666kq00",
				"uxs_uid": "4cf7c400-6eb4-11f0-a7c1-25da8ae45c20",
			},
			expectedHeaders: map[string]string{
				"User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
				"Accept":     "*/*",
			},
			expectError: false,
		},
		{
			name: "Missing targetURL",
			curlCmd: `curl -H 'accept: */*' \
  -b 'u=377shnkt.2s9y6k.1gaxgf666kq00' \
  -H 'user-agent: Mozilla/5.0'`,
			expectError: true,
		},
		{
			name: "Missing cookie",
			curlCmd: `curl 'https://community.mattermost.com/api/v4/users/ids' \
  -H 'accept: */*' \
  -H 'user-agent: Mozilla/5.0'`,
			expectedCookies: map[string]string{},
			expectedHeaders: map[string]string{
				"User-Agent": "Mozilla/5.0",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jar, endpoint, headers, err := ParseCurl(tt.curlCmd)
			if tt.expectError {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, jar)
			assert.NotNil(t, headers)
			assert.Equal(t, tt.targetURL, endpoint)

			for k, v := range tt.expectedHeaders {
				assert.Equal(t, v, headers.Get(k))
			}
		})
	}
}
