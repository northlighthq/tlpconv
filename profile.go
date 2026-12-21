package tlpconv

type Direction int

const (
	DirectionLocal Direction = iota
	DirectionRemote
)

type Tunnel struct {
	Direction  Direction
	ListenHost string
	ListenPort int
	TargetHost string
	TargetPort int
}

type Profile struct {
	Alias     string
	Host      string
	Port      int
	User      string
	SocksPort int
	Tunnels   []Tunnel
}
