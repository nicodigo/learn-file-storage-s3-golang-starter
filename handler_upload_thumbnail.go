package main

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	dbVideo, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error processing request", err)
		return
	}

	if dbVideo.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "You are not the video owner", err)
		return
	}

	const maxMemory = 10 << 20
	_ = r.ParseMultipartForm(maxMemory)

	formFile, fileHeader, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to parse thumbnail", err)
		return
	}
	defer formFile.Close()

	mediaType, _, err := mime.ParseMediaType(fileHeader.Header.Get("Content-Type"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "error processing media type", err)
		return
	}
	if mediaType != "image/jpeg" && mediaType != "image/png" {
		respondWithError(w, http.StatusBadRequest, "must be a png or jpeg image", fmt.Errorf("expected image, but found: %s", mediaType))
		return
	}

	assetPath := getAssetPath(videoID, mediaType)
	diskFilePath := cfg.getDiskAssetFP(assetPath)

	file, err := os.Create(diskFilePath)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error processing request", err)
		return
	}
	defer file.Close()

	if _, err := io.Copy(file, formFile); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Unable to create file", err)
		return
	}

	thumbnailUrl := cfg.getAssetURL(assetPath)
	dbVideo.ThumbnailURL = &thumbnailUrl

	err = cfg.db.UpdateVideo(dbVideo)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error processing request", err)
		return
	}

	respondWithJSON(w, http.StatusOK, dbVideo)
}

func getAssetPath(videoID uuid.UUID, mediaType string) string {
	extension := mediaTypeToExt(mediaType)
	return fmt.Sprintf("%s%s", videoID.String(), extension)
}

func mediaTypeToExt(mediaType string) string {
	splits := strings.Split(mediaType, "/")
	if len(splits) != 2 {
		return ".bin"
	}

	return "." + splits[1]
}

func (cfg apiConfig) getDiskAssetFP(assetPath string) string {
	return path.Join(cfg.filepathRoot, assetPath)
}

func (cfg apiConfig) getAssetURL(assetPath string) string {
	return fmt.Sprintf("http://localhost:%s/assets/%s", cfg.port, assetPath)
}
