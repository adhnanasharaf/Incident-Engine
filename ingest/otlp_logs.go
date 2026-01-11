package ingest

import (
	"encoding/json"
	"net/http"
	"time"

	"incident-engine/event"
)

type OtlpLogRequest struct {
	ResourceLogs []struct {
		Resource struct {
			Attributes []struct {
				Key   string `json:"key"`
				Value struct {
					StringValue string `json:"stringValue"`
				} `json:"value"`
			} `json:"attributes"`
		} `json:"resource"`
		ScopeLogs []struct {
			LogRecords []struct {
				TimeUnixNano uint64 `json:"timeUnixNano"`
				Body struct {
					StringValue string `json:"stringValue"`
				} `json:"body"`
			} `json:"logRecords"`
		} `json:"scopeLogs"`
	} `json:"resourceLogs"`
}

func LogsHandler(events chan<- event.Event) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req OtlpLogRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		for _, rl := range req.ResourceLogs {
			service := "unknown"

			for _, attr := range rl.Resource.Attributes {
				if attr.Key == "service.name" {
					service = attr.Value.StringValue
				}
			}

			for _, sl := range rl.ScopeLogs {
				for _, lr := range sl.LogRecords {
					evt := event.Event{
						Service:   service,
						Type:      event.LogEvent,
						Message:   lr.Body.StringValue,
						Timestamp: time.Unix(0, int64(lr.TimeUnixNano)),
						ReceivedAt: time.Now(),
					}

					events <- evt
				}
			}
		}

		w.WriteHeader(http.StatusAccepted)
	}
}
