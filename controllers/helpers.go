package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func parseUintParam(ctx *gin.Context, name string) (uint, bool) {
	raw := ctx.Param(name)
	id, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}

	return uint(id), true
}

func handleDBError(ctx *gin.Context, err error, resource string) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": resource + " not found"})
		return
	}

	ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}

func parseTimeField(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("missing time value")
	}

	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}

	if t, err := time.Parse("15:04:05", value); err == nil {
		return t, nil
	}

	if t, err := time.Parse("15:04", value); err == nil {
		return t, nil
	}

	return time.Time{}, errors.New("unknown time format")
}

func normalizePeriod(period string) (string, error) {
	period = strings.TrimSpace(period)
	if strings.Count(period, "-") == 1 {
		return period + "-01", nil
	}
	if strings.Count(period, "-") == 2 {
		if _, err := time.Parse("2006-01-02", period); err != nil {
			return "", err
		}
		return period, nil
	}

	return "", errors.New("invalid period")
}
