package main

import (
	"log"
	"math/rand"
	"time"

	"github.com/nats-io/nats.go"

	pb "airplane-system/proto"
	"google.golang.org/protobuf/proto"
)

func main() {
	nc, err := nats.Connect("nats://nats:4222")
	if err != nil {
		log.Fatal(err)
	}

	rand.Seed(time.Now().UnixNano())

	for {
		data := pb.AirplanePosition{
			AirplaneId: randomId(),
			Lat:        randomRange(10, 20),
			Lng:        randomRange(105, 110),
			Altitude:   randomRange(1000, 10000),
			Speed:      randomRange(300, 900),
			Heading:    randomRange(0, 359),
			Timestamp:  time.Now().UnixMilli(),
			IsShow:     true,
		}

		bin, _ := proto.Marshal(&data)
		nc.Publish("simulator.airplane", bin)

		time.Sleep(200 * time.Millisecond)
	}
}

func randomRange(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func randomId() string {
	return "PLN-" + time.Now().Format("150405") // đơn giản
}
