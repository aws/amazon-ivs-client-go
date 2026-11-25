//go:build cgo

package realtime

/*
#cgo pkg-config: aws-ivs-realtime-1.50.0-rc.2
#cgo LDFLAGS: -Wl,-rpath,$ORIGIN -Wl,-z,now
*/
import "C"
