package contract

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Sonora-Multiroom/sonora-cli/hub"
)

// HUB-042 (API 0.1.36): a 422 from POST /api/v2/play and POST /api/v2/routes
// carries a "reason" when a link could not be resolved, so the CLI can say what
// to do next. A 422 without a reason (a give-way) or with an unknown one keeps
// the general failure message.

const resolutionDetail = "Failed to create route from playback_123 to office: SoundCloud track is private"

func serveProblem422(t *testing.T, reason, detail string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{
			"type":   "urn:multiroom:error:route-error",
			"title":  "Route Error",
			"status": 422,
		}
		if detail != "" {
			body["detail"] = detail
		}
		if reason != "" {
			body["reason"] = reason
		}
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// failures runs the same 422 through both operations that can return it.
func failures(t *testing.T, srv *httptest.Server) map[string]error {
	t.Helper()
	client := hub.NewClient()
	_, playErr := hub.Playback(context.Background(), client, srv.URL,
		hub.PlaybackRequest{URI: "https://soundcloud.com/a/b", TargetID: "office", TargetType: "SINGLE_OUTPUT"})
	_, routeErr := hub.CreateRoute(context.Background(), client, srv.URL,
		hub.CreateRouteRequest{InputID: "in-1", TargetID: "office", TargetType: "SINGLE_OUTPUT"})
	return map[string]error{"play": playErr, "route": routeErr}
}

func TestResolutionFailure_ReasonGivesAHint(t *testing.T) {
	cases := []struct {
		reason string
		hint   string
	}{
		{hub.ReasonInvalidInput, "correct the link"},
		{hub.ReasonUnsupportedResource, "correct the link"},
		{hub.ReasonPrivateResource, "this link cannot be played"},
		{hub.ReasonBlockedResource, "this link cannot be played"},
		{hub.ReasonUpstreamAuthFailed, "try again later"},
		{hub.ReasonUpstreamUnavailable, "try again later"},
		{hub.ReasonUpstreamProtocolError, "try again later"},
	}
	for _, tc := range cases {
		t.Run(tc.reason, func(t *testing.T) {
			srv := serveProblem422(t, tc.reason, resolutionDetail)
			for op, err := range failures(t, srv) {
				if err == nil {
					t.Fatalf("%s: expected an error", op)
				}
				class, msg := hub.ClassifyError(err)
				if class != hub.ClassRouteFailed {
					t.Errorf("%s: class = %v, want ClassRouteFailed", op, class)
				}
				if want := resolutionDetail + "; " + tc.hint; msg != want {
					t.Errorf("%s: message = %q, want %q", op, msg, want)
				}
			}
		})
	}
}

func TestResolutionFailure_NoReasonKeepsGeneralMessage(t *testing.T) {
	srv := serveProblem422(t, "", "A newer play replaced this one")
	for op, err := range failures(t, srv) {
		class, msg := hub.ClassifyError(err)
		if class != hub.ClassRouteFailed || msg != "A newer play replaced this one" {
			t.Errorf("%s: got (%v, %q)", op, class, msg)
		}
	}
}

func TestResolutionFailure_UnknownReasonKeepsGeneralMessage(t *testing.T) {
	srv := serveProblem422(t, "SOMETHING_NEW", resolutionDetail)
	for op, err := range failures(t, srv) {
		class, msg := hub.ClassifyError(err)
		if class != hub.ClassRouteFailed || msg != resolutionDetail {
			t.Errorf("%s: got (%v, %q)", op, class, msg)
		}
	}
}

func TestResolutionFailure_EmptyDetailStillHints(t *testing.T) {
	srv := serveProblem422(t, hub.ReasonUpstreamUnavailable, "")
	for op, err := range failures(t, srv) {
		class, msg := hub.ClassifyError(err)
		if class != hub.ClassRouteFailed || msg != "Route Error; try again later" {
			t.Errorf("%s: got (%v, %q)", op, class, msg)
		}
	}
}
