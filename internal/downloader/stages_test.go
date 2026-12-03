package downloader

import (
	"testing"
)

func TestStageTrackerSeparateVideoAndAudio(t *testing.T) {
	tr := newStageTracker("video")

	// 1. Detect separate streams (137+140)
	if !tr.handleFormatInfo("[info] abc: Downloading 1 format(s): 137+140") {
		t.Fatal("expected format info to be parsed")
	}

	// 2. Video destination starts video stage
	tr.handleDestination(`C:\Downloads\Video.f137.mp4`)
	tr.handleProgress(50, "2.0MiB/s", "00:10")
	stages, cur, overall, _, _, _, _ := tr.snapshot()
	if cur != "Downloading Video" {
		t.Fatalf("expected Downloading Video, got %q", cur)
	}
	if stages[0].Status != "active" || stages[0].Progress != 50 {
		t.Fatalf("unexpected video stage: %+v", stages[0])
	}
	if overall < 29 || overall > 31 {
		t.Fatalf("expected ~30%% overall at 50%% video, got %.2f", overall)
	}

	// 3. Audio destination completes video and starts audio stage
	tr.handleDestination(`C:\Downloads\Video.f140.m4a`)
	tr.handleProgress(50, "1.0MiB/s", "00:05")
	stages, cur, overall2, _, _, _, _ := tr.snapshot()
	if cur != "Downloading Audio" {
		t.Fatalf("expected Downloading Audio, got %q", cur)
	}
	if stages[0].Status != "completed" {
		t.Fatalf("expected video stage completed, got %q", stages[0].Status)
	}
	if stages[1].Status != "active" || stages[1].Progress != 50 {
		t.Fatalf("unexpected audio stage: %+v", stages[1])
	}
	if overall2 <= overall {
		t.Fatalf("expected monotonic overall progress, got %.2f <= %.2f", overall2, overall)
	}

	// 4. Merger stage
	tr.handleProcessing("merge", "Merging video and audio...")
	stages, cur, overall3, _, _, _, isProc := tr.snapshot()
	if !isProc || cur != "Merging" || stages[2].Status != "active" {
		t.Fatalf("unexpected merge state: cur=%q isProc=%v stage=%+v", cur, isProc, stages[2])
	}
	if overall3 <= overall2 {
		t.Fatalf("expected overall progress to advance in merge, got %.2f", overall3)
	}

	// 5. Finalize stage -> Completed
	tr.beginFinalize()
	stages, cur, _, _, _, _, _ = tr.snapshot()
	if cur != "Finalizing" || stages[2].Status != "completed" || stages[3].Status != "active" {
		t.Fatalf("unexpected finalize state: cur=%q stages=%+v", cur, stages)
	}

	tr.completeFinalize()
	stages, cur, overallFinal, _, _, _, _ := tr.snapshot()
	if cur != "Completed" || overallFinal != 100 {
		t.Fatalf("expected Completed at 100%%, got cur=%q overall=%.2f", cur, overallFinal)
	}
	for _, s := range stages {
		if s.Status != "completed" {
			t.Fatalf("expected all stages completed, got %+v", s)
		}
	}
}

func TestStageTrackerCombinedFormatSkipsAudioAndMerge(t *testing.T) {
	tr := newStageTracker("video")
	tr.handleFormatInfo("[info] abc: Downloading 1 format(s): 22")
	tr.handleDestination(`C:\Downloads\Video.mp4`)
	tr.handleProgress(50, "3.0MiB/s", "00:04")

	stages, cur, overall, _, _, _, _ := tr.snapshot()
	if cur != "Downloading Video" {
		t.Fatalf("expected Downloading Video, got %q", cur)
	}
	if stages[1].Key != "audio" || stages[1].Status != "skipped" {
		t.Fatalf("expected audio stage skipped, got %+v", stages[1])
	}
	if stages[2].Key != "merge" || stages[2].Status != "skipped" {
		t.Fatalf("expected merge stage skipped, got %+v", stages[2])
	}
	if overall < 47 || overall > 48 {
		t.Fatalf("expected ~47.5%% overall for 50%% combined format, got %.2f", overall)
	}
}

func TestStageTrackerAudioModeAndFailure(t *testing.T) {
	tr := newStageTracker("audio")
	tr.handleDestination(`C:\Downloads\Track.webm`)
	tr.handleProgress(100, "", "")
	tr.handleProcessing("extract", "Extracting audio with FFmpeg...")

	failedStage := tr.failCurrentStage("FFmpeg conversion failed")
	if failedStage != "Extracting Audio" {
		t.Fatalf("expected failedStage 'Extracting Audio', got %q", failedStage)
	}
	stages, _, _, _, _, _, _ := tr.snapshot()
	if stages[1].Status != "failed" || stages[1].Error != "FFmpeg conversion failed" {
		t.Fatalf("expected extract stage failed, got %+v", stages[1])
	}
}
