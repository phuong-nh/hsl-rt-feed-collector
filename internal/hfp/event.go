// Package hfp models HSL's high-frequency positioning (HFP) v2 payloads.
//
// Docs: https://digitransit.fi/en/developers/apis/5-realtime-api/vehicle-positions/high-frequency-positioning/
// Generated using Claude AI, with manual edits to match the HFP v2 spec.
//
// Where the live stream differed from the docs (December 2026):
//   - stop: documented as a string; only ferries send one, others send a number.
//   - line: documented as an integer; metros send a string.
//   - block: undocumented, sent on VJA and VJOUT. Kept in Event.Extra.
//   - Fields besides lat, long and stop can also be null.
package hfp

import (
	"encoding/json"
	"encoding/json/jsontext"
	"time"
)

// EventType is the single top-level key of a payload, such as "VP".
type EventType string

const (
	VehiclePosition      EventType = "VP"
	Due                  EventType = "DUE"
	Arrival              EventType = "ARR"
	Departure            EventType = "DEP"
	Arrived              EventType = "ARS"
	ReadyToDepart        EventType = "PDE"
	Passed               EventType = "PAS"
	Waiting              EventType = "WAIT"
	DoorsOpened          EventType = "DOO"
	DoorsClosed          EventType = "DOC"
	TrafficLightRequest  EventType = "TLR"
	TrafficLightResponse EventType = "TLA"
	DriverSignIn         EventType = "DA"
	DriverSignOut        EventType = "DOUT"
	BlockSelected        EventType = "BA"
	BlockSignOut         EventType = "BOUT"
	JourneySignIn        EventType = "VJA"
	JourneySignOff       EventType = "VJOUT"
)

// Event is the object stored under the event type key.
//
// A null or missing value is nil for pointers and "" for strings and json.Number.
// An empty json.Number is re-encoded as 0.
type Event struct {
	// Vehicle
	Operator int    `json:"oper"` // running the trip; may differ from the topic's operator
	Vehicle  int    `json:"veh"`
	Seq      *int   `json:"seq"`   // metros only
	Label    string `json:"label"` // ferries only

	Time     time.Time `json:"tst"`
	UnixTime int64     `json:"tsi"`

	// Movement
	Speed        *float64 `json:"spd"` // m/s
	Heading      *int     `json:"hdg"` // degrees clockwise from north
	Lat          *float64 `json:"lat"`
	Long         *float64 `json:"long"`
	Acceleration *float64 `json:"acc"`  // m/s^2
	Odometer     *int     `json:"odo"`  // metres since trip start; unreliable
	DoorStatus   *int     `json:"drst"` // 0 closed, 1 open
	Location     string   `json:"loc"`  // GPS, ODO, MAN, DR or N/A

	// Journey
	Designation  string      `json:"desi"` // route number shown to passengers
	Direction    string      `json:"dir"`  // "1" or "2" (GTFS 0 or 1)
	Route        string      `json:"route"`
	OperatingDay string      `json:"oday"`  // may be the day before tst after midnight
	Start        string      `json:"start"` // HH:mm, local time
	Journey      *int        `json:"jrn"`
	Line         json.Number `json:"line"` // see package comment
	Delay        *int        `json:"dl"`   // seconds; negative is behind schedule
	Stop         json.Number `json:"stop"` // see package comment
	Occupancy    *int        `json:"occu"` // 0 to 100

	// Stop events only
	ScheduledArrival   *time.Time `json:"ttarr"`
	ScheduledDeparture *time.Time `json:"ttdep"`

	DriverType *int `json:"dr-type"` // 0 service technician, 1 driver

	TrafficLight

	// Extra collects the members not modelled above; nil if there are none.
	Extra jsontext.Value `json:",embed"`
}

// TrafficLight holds the fields of TLR and TLA events.
type TrafficLight struct {
	RequestID      *int   `json:"tlp-requestid"`
	RequestType    string `json:"tlp-requesttype"`
	PriorityLevel  string `json:"tlp-prioritylevel"`
	Reason         string `json:"tlp-reason"`
	Attempt        *int   `json:"tlp-att-seq"`
	Decision       string `json:"tlp-decision"` // ACK or NAK
	JunctionID     *int   `json:"sid"`
	SignalGroupID  *int   `json:"signal-groupid"`
	SignalGroupNbr *int   `json:"tlp-signalgroupnbr"`
	LineConfigID   *int   `json:"tlp-line-configid"`
	PointConfigID  *int   `json:"tlp-point-configid"`
	Frequency      *int   `json:"tlp-frequency"`
	Protocol       string `json:"tlp-protocol"` // MQTT or KAR-MQTT
}
