package util

import (
	"math"
	"time"
)

const numDays = 366

type contrArray = [numDays]int

// TimeDiffInDays returns the difference in days between today and the given day.
func TimeDiffInDays(day string) int {
	today := time.Now()
	layout := "2006-01-02T15:04:05Z07:00"
	t, _ := time.Parse(layout, day)
	daysDiff := (today.Sub(t).Hours()) / 24
	return int(math.Round(daysDiff))
}

// AddToMap computes the day index for the given timestamp and increments its count.
// Timestamps older than a year (index <= 0) are ignored.
func AddToMap(aMap map[int]int, time string) {
	index := 365 - TimeDiffInDays(time)
	if index > 0 {
		i, ok := aMap[index]
		if !ok {
			aMap[index] = 1
		} else {
			aMap[index] = i + 1
		}
	}
}

// ComputeContr merges issues, pulls, and commits maps into a single contribution array.
func ComputeContr(mIssues map[int]int, mPulls map[int]int, mCommits map[int]int) contrArray {
	var result contrArray
	arrIssues := GetContr(mIssues)
	arrPulls := GetContr(mPulls)
	arrCommits := GetContr(mCommits)
	for i := 0; i < numDays; i++ {
		result[i] = arrIssues[i] + arrPulls[i] + arrCommits[i]
	}
	return result
}

// GetContr converts a day-index map into a fixed-length contribution array.
func GetContr(m map[int]int) contrArray {
	var arr contrArray
	for key, value := range m {
		arr[key] = value
	}
	return arr
}
