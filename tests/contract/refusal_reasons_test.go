package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Sonora-Multiroom/sonora-cli/hub"
)

// HUB-044 (API 0.1.37): the 409 reasons for a request the hub refused or could
// not apply. Each says what to do next, and none may be retried automatically.

// detailSaysIt marks the reasons whose detail from the hub already says what to
// do, so the hint is only for an answer without one.
var refusalHints = []struct {
	reason, hint string
	detailSaysIt bool
}{
	{hub.ReasonOutputUnreachable, "retrying will not help until the hub's configuration changes and it restarts", true},
	{hub.ReasonRouteEnded, "start it again if still wanted", false},
	{hub.ReasonRouteNotLive, "retry once the route is live", false},
	{hub.ReasonStoppedByCommand, "a newer command stopped or replaced it; retrying could undo that command", true},
}

func TestRefusalReason_MessageAndIsNotTransient(t *testing.T) {
	const detail = "The request was refused"
	for name, call := range routeRefusingCalls {
		for _, tc := range refusalHints {
			t.Run(name+"/"+tc.reason, func(t *testing.T) {
				srv := httptest.NewServer(admissionProblem(tc.reason, "", detail))
				defer srv.Close()

				err := call(srv.URL)
				class, msg := hub.ClassifyError(err)
				want := detail
				if !tc.detailSaysIt {
					want += "; " + tc.hint
				}
				if class != hub.ClassConflict || msg != want {
					t.Errorf("ClassifyError = (%v, %q), want (ClassConflict, %q)", class, msg, want)
				}
				if hub.IsTransientConflict(err) {
					t.Error("IsTransientConflict = true, want false")
				}
			})
		}
	}
}

func TestRefusalReason_NoDetailNorTitleStillHints(t *testing.T) {
	for _, tc := range refusalHints {
		t.Run(tc.reason, func(t *testing.T) {
			err := &hub.APIError{StatusCode: http.StatusConflict, Reason: tc.reason}
			class, msg := hub.ClassifyError(err)
			if want := "the hub refused the request; " + tc.hint; class != hub.ClassConflict || msg != want {
				t.Errorf("ClassifyError = (%v, %q), want (ClassConflict, %q)", class, msg, want)
			}
		})
	}
}
