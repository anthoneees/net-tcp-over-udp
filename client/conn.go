// handles client connection state and sliding window
package main

// hold connection state enum
// map of unique connection

type ConnectionState int

const (
	Listen = iota
	SynSent
	SynRecv
	Established
	FinWait1
	FinWait2
	CloseWait
	Closing
	LastAck
	TimeWait
	Closed
)

var stateName = map[ConnectionState]string{
	Listen:      "LISTEN",
	SynSent:     "SYN-SENT",
	SynRecv:     "SYN-RECEIVED",
	Established: "ESTABLISHED",
	FinWait1:    "FIN-WAIT-1",
	FinWait2:    "FIN-WAIT-2",
	CloseWait:   "CLOSE-WAIT",
	Closing:     "CLOSING",
	LastAck:     "LAST-ACK",
	TimeWait:    "TIME-WAIT",
	Closed:      "CLOSED",
}

func (cs ConnectionState) String() string {
	return stateName[cs]
}

func transition(c ConnectionState) ConnectionState {
	switch c {
	default:
		return Closed
	}
}

func conn() {
}
