package backup

import "testing"

// Schritte: ein Wechsel von Schritt oder Repository schließt den vorigen, "done" beginnt keinen
// neuen, und die Spalte progress trägt Fortschritt und Schritte gemeinsam.
func TestTrackStepAndProgressDoc(t *testing.T) {
	r := Run{Step: stepLock, Repository: "a"}
	trackStep(&r, 1000)
	r.Step = stepCreate
	trackStep(&r, 3000)
	trackStep(&r, 4000) // gleicher Schritt: nichts Neues
	r.Repository = "b"
	trackStep(&r, 9000)
	r.Step = stepDone
	trackStep(&r, 12000)
	want := []StepTime{
		{Step: stepLock, Repository: "a", Start: 1000, End: 3000},
		{Step: stepCreate, Repository: "a", Start: 3000, End: 9000},
		{Step: stepCreate, Repository: "b", Start: 9000, End: 12000},
	}
	if len(r.Steps) != len(want) {
		t.Fatalf("steps = %+v", r.Steps)
	}
	for i := range want {
		if r.Steps[i] != want[i] {
			t.Fatalf("step %d = %+v, want %+v", i, r.Steps[i], want[i])
		}
	}
	r.Progress = Progress{Files: 7, OriginalSize: 42}
	var back Run
	decodeProgress(encodeProgress(r), &back)
	if back.Progress.Files != 7 || back.Progress.OriginalSize != 42 || len(back.Steps) != 3 {
		t.Fatalf("decoded = %+v", back)
	}
	// Alte Einträge ohne Schritte bleiben lesbar.
	var old Run
	decodeProgress(`{"files":3,"originalSize":9}`, &old)
	if old.Progress.Files != 3 || len(old.Steps) != 0 {
		t.Fatalf("old = %+v", old)
	}
}
