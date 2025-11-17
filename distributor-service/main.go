package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/nats-io/nats.go"

	pb "airplane-system/proto"

	"google.golang.org/protobuf/proto"
)

func main() {

	InitDB()

	nc, _ := nats.Connect("nats://nats:4222")

	//-----------------------------------------------------
	// 1. Subscribe simulator → save DB → forward FE
	//-----------------------------------------------------
	nc.Subscribe("simulator.airplane", func(msg *nats.Msg) {
		var ap pb.AirplanePosition
		proto.Unmarshal(msg.Data, &ap)

		DB.Exec(
			`INSERT INTO airplane_positions 
             (airplane_id, lat, lng, altitude, speed, heading, timestamp, is_show)
             VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			ap.AirplaneId,
			ap.Lat,
			ap.Lng,
			ap.Altitude,
			ap.Speed,
			ap.Heading,
			ap.Timestamp,
			ap.IsShow,
		)

		// Forward realtime qua NATS cho FE
		nc.Publish("realtime.airplane", msg.Data)
	})

	//-----------------------------------------------------
	// 2. REST API for Replay
	//-----------------------------------------------------
	r := mux.NewRouter()
	r.HandleFunc("/replay", StartReplayHandler(nc)).Methods("POST")

	log.Println("Distributor service running on :8080")
	http.ListenAndServe(":8080", r)
}
