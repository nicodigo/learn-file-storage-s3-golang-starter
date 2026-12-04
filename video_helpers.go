package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
)

type streamsOutput struct {
	Streams []struct {
		Index  int `json:"index"`
		Width  int `json:"width,omitempty"`
		Height int `json:"height,omitempty"`
	} `json:"streams"`
}

func getVideoAspectRatio(filepath string) (string, error) {
	cmd := exec.Command("ffprobe",
		"-v",
		"error",
		"-print_format",
		"json",
		"-show_streams",
		filepath)

	output := bytes.Buffer{}
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return "", err
	}

	var streams streamsOutput
	if err := json.Unmarshal(output.Bytes(), &streams); err != nil {
		return "", err
	}

	return getAspectRatio(streams.Streams[0].Height, streams.Streams[0].Width)
}

func getAspectRatio(h, w int) (string, error) {
	if h == 0 {
		return "", fmt.Errorf("Division by zero")
	}

	tolerance := 0.01

	ratio := float64(w) / float64(h)

	if math.Abs(ratio-16.0/9.0) < tolerance {
		return "landscape", nil
	}

	if math.Abs(ratio-9.0/16.0) < tolerance {
		return "portrait", nil
	}

	return "other", nil
}

func processVideoForFastStart(filepath string) (string, error) {
	outFilepath := filepath + ".processing"
	cmd := exec.Command("ffmpeg",
		"-i",
		filepath,
		"-c",
		"copy",
		"-movflags",
		"faststart",
		"-f",
		"mp4",
		outFilepath)

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return outFilepath, nil
}
