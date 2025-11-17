package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nats-io/nats.go"

	pb "airplane-system/proto"

	"google.golang.org/protobuf/proto"
)

type ReplayPayload struct {
	StartTime   int64   `json:"start_time"`
	EndTime     int64   `json:"end_time"`
	SpeedFactor float64 `json:"speed_factor"`
}

func StartReplayHandler(nc *nats.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var req ReplayPayload
		json.NewDecoder(r.Body).Decode(&req)

		rows := []pb.AirplanePosition{}
		DB.Select(&rows,
			`SELECT airplane_id, lat, lng, altitude, speed, heading, timestamp, is_show 
			 FROM airplane_positions 
			 WHERE timestamp BETWEEN $1 AND $2 ORDER BY timestamp ASC`,
			req.StartTime, req.EndTime,
		)

		go func() {
			for i := 0; i < len(rows)-1; i++ {
				bin, _ := proto.Marshal(&rows[i])
				nc.Publish("realtime.airplane", bin)

				// Giữ đúng khoảng thời gian mô phỏng
				diff := rows[i+1].Timestamp - rows[i].Timestamp
				time.Sleep(time.Duration(float64(diff)/req.SpeedFactor) * time.Millisecond)
			}
		}()

		w.Write([]byte(`{"status":"replay_started"}`))
	}
}
