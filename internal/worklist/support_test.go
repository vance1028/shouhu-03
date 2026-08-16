package worklist_test

import "shouhu/internal/model"

// sightingAt builds an unnamed frame off one post at one day and hour.
func sightingAt(id, cameraID string, day, hour int) model.Sighting {
	return model.Sighting{
		ID:       id,
		CameraID: cameraID,
		Day:      day,
		Hour:     hour,
		Head:     1,
	}
}
