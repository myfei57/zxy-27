package console

import (
	"elevator/internal/audit"
	"elevator/internal/elevator"
	"elevator/internal/ns"
	"elevator/internal/part"
	"elevator/internal/quota"
	"elevator/internal/rescue"
	"elevator/internal/ride"
	"elevator/internal/upkeep"
)

// Dependencies are the domain services the console renders.
type Dependencies struct {
	NS        *ns.Service
	Elevators *elevator.Service
	Rides     *ride.Service
	Upkeep    *upkeep.Service
	Parts     *part.Service
	Rescues   *rescue.Service
	Quotas    *quota.Service
	Audits    *audit.Service
}

// Server hosts the HTTP API and the embedded frontend pages.
type Server struct {
	deps Dependencies
}

// NewServer builds the console over the given services.
func NewServer(deps Dependencies) *Server {
	return &Server{deps: deps}
}
