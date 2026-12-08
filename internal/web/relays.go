package web

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/bruli-lab/waterSystemAdmin/internal/api"
)

type relay struct {
	ID   int
	Name string
}

var relays = []relay{
	{ID: 1, Name: "Relay 1"},
	{ID: 2, Name: "Relay 2"},
	{ID: 3, Name: "Relay 3"},
	{ID: 4, Name: "Relay 4"},
	{ID: 5, Name: "Fertilizer pump"},
	{ID: 6, Name: "Air pump"},
	{ID: 7, Name: "Clean valve"},
	{ID: 8, Name: "Fertilizer valve"},
}

var relayTestErrors = map[int]string{
	http.StatusBadRequest:          "the relay does not exist",
	http.StatusUnauthorized:        "the API token is missing or invalid",
	http.StatusConflict:            "a clean cycle is running",
	http.StatusInternalServerError: "the GPIO failed, the relay may be in use by an irrigation (see journalctl -u water_system)",
}

func (a *App) Relays(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, &view{Template: "relays.html", Page: pageRelays, Title: "Relays", Data: relays, Refresh: true})
}

func (a *App) TestRelays(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.failure(w, r, "/relays", "Could not test the relays", err)
		return
	}
	selected, err := selectedRelays(r.Form["relays"])
	if err != nil {
		a.failure(w, r, "/relays", "Could not test the relays", err)
		return
	}
	var tested, failed []string
	var errs []error
	for _, rl := range selected {
		if err := a.api.Relays.Test(r.Context(), rl.ID); err != nil {
			if se, ok := errors.AsType[*api.StatusError](err); ok {
				if reason, known := relayTestErrors[se.Code]; known {
					err = fmt.Errorf("%s: %w", reason, err)
				}
			}
			failed = append(failed, rl.Name)
			errs = append(errs, err)
			continue
		}
		tested = append(tested, rl.Name)
	}
	okMsg := strings.Join(tested, ", ") + " switched on and off correctly."
	if len(failed) == 0 {
		a.success(w, r, "/relays", okMsg)
		return
	}
	if len(tested) > 0 {
		session, _ := a.sessions.Get(r, sessionName)
		session.AddFlash(okMsg, flashSuccess)
	}
	err = errs[0]
	if len(errs) > 1 {
		for i := range errs {
			errs[i] = fmt.Errorf("%s: %w", failed[i], errs[i])
		}
		err = errors.Join(errs...)
	}
	a.failure(w, r, "/relays", "Could not test "+strings.Join(failed, ", "), err)
}

func selectedRelays(values []string) ([]relay, error) {
	ids := make([]int, 0, len(values))
	for _, v := range values {
		id, err := strconv.Atoi(v)
		if err != nil || !slices.ContainsFunc(relays, func(rl relay) bool { return rl.ID == id }) {
			return nil, fmt.Errorf("unknown relay %q", v)
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, errors.New("no relay selected")
	}
	var selected []relay
	for _, rl := range relays {
		if slices.Contains(ids, rl.ID) {
			selected = append(selected, rl)
		}
	}
	return selected, nil
}
