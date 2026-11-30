package main

import (
	"fmt"
	"os"
	"path"
	"strings"
)

func (cfg apiConfig) ensureAssetsDir() error {
	if _, err := os.Stat(cfg.assetsRoot); os.IsNotExist(err) {
		return os.Mkdir(cfg.assetsRoot, 0755)
	}
	return nil
}

func getAssetPath(fileName string, mediaType string) string {
	extension := mediaTypeToExt(mediaType)
	return fmt.Sprintf("%s%s", fileName, extension)
}

func mediaTypeToExt(mediaType string) string {
	splits := strings.Split(mediaType, "/")
	if len(splits) != 2 {
		return ".bin"
	}

	return "." + splits[1]
}

func (cfg apiConfig) getDiskAssetFP(assetPath string) string {
	return path.Join(cfg.assetsRoot, assetPath)
}

func (cfg apiConfig) getAssetURL(assetPath string) string {
	return fmt.Sprintf("http://localhost:%s/assets/%s", cfg.port, assetPath)
}

func (cfg apiConfig) getBucketObjURL(assetPath string) string {
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", cfg.s3Bucket, cfg.s3Region, assetPath)
}
