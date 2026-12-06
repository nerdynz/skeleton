package main

import (
	"github.com/nerdynz/datastore"
	"github.com/nerdynz/mantra"
	"github.com/nerdynz/media"
	"github.com/nerdynz/skeleton/rpc/access"
	"github.com/nerdynz/skeleton/rpc/person"
)

func registerRoutes(r *mantra.CustomRouter, store *datastore.Datastore, mediaSvc *media.Service) {
	// mantra's router lowercases request paths, which breaks twirp's mixed case ones
	// (/twirp/skeleton.PersonRPC/...) and uploaded file names
	r.Mux.CaseSensitive = true

	// the spa's login screen talks to these (see spa/src/access)
	r.GET("/session", access.SessionHandler, mantra.OPEN)
	r.POST("/session/password", access.PasswordLoginHandler, mantra.OPEN)
	r.POST("/session/code", access.SendCodeHandler, mantra.OPEN)
	r.POST("/session", access.LoginHandler, mantra.OPEN)

	r.POST("/logout", access.LogoutHandler, mantra.OPEN)

	// twirp servers are mounted SECURE: mantra then puts the logged in user's site on the context
	// as "site_ulid", which the generated rpc helpers scope their queries to
	r.Twirp(person.NewServer(store), mantra.SECURE)

	// /image, /images, /file and /files, used by satchel's upload components (see ../media docs/uploads.md)
	media.Mount(mediaSvc, r.Mux.Register)
	r.Mux.Handle(mediaSvc.ImagePath()+"/", mediaSvc.ImageServer())
}
