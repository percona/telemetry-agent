// Copyright (C) 2024 Percona LLC
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package platform

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	genericv1 "github.com/percona/platform/gen/telemetry/generic"
	"github.com/stretchr/testify/require"
)

func TestSendTelemetryResponseBodyLimit(t *testing.T) {
	t.Parallel()

	// 1 MiB of zeros compresses to about 1 KiB.
	var gzipped bytes.Buffer

	gw := gzip.NewWriter(&gzipped)
	_, err := gw.Write(make([]byte, 1<<20))
	require.NoError(t, err)
	require.NoError(t, gw.Close())

	tests := []struct {
		name            string
		contentEncoding string
		body            []byte
		wantErr         error
	}{
		{
			name: "small response",
			body: []byte("{}"),
		},
		{
			name:            "gzip response inflating over the limit",
			contentEncoding: "gzip",
			body:            gzipped.Bytes(),
			wantErr:         resty.ErrResponseBodyTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				if tt.contentEncoding != "" {
					w.Header().Set("Content-Encoding", tt.contentEncoding)
				}

				_, _ = w.Write(tt.body)
			}))
			t.Cleanup(srv.Close)

			c := New(WithBaseURL(srv.URL))

			err := c.SendTelemetry(t.Context(), "", &genericv1.ReportRequest{})
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
