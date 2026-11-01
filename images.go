package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/cschleiden/go-workflows/client"
	"github.com/go-zoo/bone"
	"github.com/google/uuid"
	"github.com/nerdynz/datastore"
	"github.com/nerdynz/fileupload"
	img "github.com/nerdynz/skeleton/rpc/image"
	"github.com/nerdynz/skeleton/rpc/workflows"
)

// uploadFolder is where originals (and the processed _<size>.webp crops) land; served at /static/
const uploadFolder = "./static/"

// wfc starts image processing workflows; nil when the workflow backend isn't available
var wfc *client.Client

// uploadImageHandler backs <image-upload>: a new file creates an image, otherwise the crop of the
// image named by the ulid form value is updated. either way the image is reprocessed.
func uploadImageHandler(w http.ResponseWriter, req *http.Request, ds *datastore.Datastore) {
	ctx := req.Context()
	siteUlid := siteULID(ctx)

	ih := img.NewImageHelper(ds)
	i, err := ih.Load(ctx, req.FormValue("ulid"))

	// ulid not provided or any problems then create a new image otherwise use the existing image
	if req.FormValue("ulid") == "" || err != nil {
		i = ih.New(siteUlid)
		_, fullpath, err := fileupload.FromRequestToFile(req, uploadFolder)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		i.Image = strings.TrimPrefix(fullpath, ".")
	}

	fields := map[string]*float64{
		"x":             &i.Left,
		"y":             &i.Top,
		"scale":         &i.Scale,
		"naturalWidth":  &i.OriginalWidth,
		"naturalHeight": &i.OriginalHeight,
		"cropWidth":     &i.CropWidth,
		"cropHeight":    &i.CropHeight,
	}
	for name, field := range fields {
		v, err := strconv.ParseFloat(req.FormValue(name), 64)
		if err != nil {
			http.Error(w, name+": "+err.Error(), http.StatusBadRequest)
			return
		}
		*field = v
	}
	if i.Scale == 0 {
		i.Scale = 1
	}
	i.IsProcessed = false

	if err := ih.Save(ctx, i); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if wfc != nil {
		_, err = wfc.CreateWorkflowInstance(ctx, client.WorkflowInstanceOptions{
			Queue:      workflows.Queue,
			InstanceID: uuid.NewString(),
		}, workflows.ImageProcessingWorkflow, i.ImageUlid, siteUlid)
		if err != nil {
			slog.Error("error creating image processing workflow", "err", err)
		}
	}

	writeJSON(w, i)
}

func getImageHandler(w http.ResponseWriter, req *http.Request, ds *datastore.Datastore) {
	ulid := bone.GetValue(req, "ulid")
	if ulid == "" {
		http.Error(w, "ulid is required", http.StatusBadRequest)
		return
	}

	i, err := img.NewImageHelper(ds).Load(req.Context(), ulid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, i)
}

func deleteImageHandler(w http.ResponseWriter, req *http.Request, ds *datastore.Datastore) {
	ulid := bone.GetValue(req, "ulid")
	if ulid == "" {
		http.Error(w, "ulid is required", http.StatusBadRequest)
		return
	}

	ok, err := img.NewImageHelper(ds).Delete(req.Context(), ulid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, v any) {
	js, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(js)
}
