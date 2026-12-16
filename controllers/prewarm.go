package controllers

import (
	"log"
	"time"

	"goquickactu/internal/keywords"
	"goquickactu/topics"
)

// prewarmTrends is how many trending subjects get their synthesis written
// ahead of any visit. Each costs about a minute of the local model.
const prewarmTrends = 10

const (
	// Keywords to define after an aggregation: the most used of the last
	// days, a limited number each time.
	definitionLookback = 7 * 24 * time.Hour
	maxNewDefinitions  = 40
)

// PrewarmSyntheses writes ahead the syntheses visitors are most likely to
// open: the top trending subjects and every news type, over the last 24
// hours. Those whose articles did not change are skipped. Meant to run
// after each aggregation. It ends with the definitions of the most used
// keywords.
func PrewarmSyntheses() {
	start := time.Now()
	var done, failed int
	count := func(what string, err error) {
		if err != nil {
			failed++
			log.Printf("prewarm: %s: %v", what, err)
			return
		}
		done++
	}

	trends, err := computeTrends(time.Now(), defaultTopicHours, prewarmTrends)
	if err != nil {
		log.Printf("prewarm: trending subjects: %v", err)
	}
	for _, t := range trends {
		count(t.Keyword, warmKeyword(t.Keyword))
	}
	for _, topic := range topics.Topics {
		count(topic, topicPeriod(topic, defaultTopicHours).warm())
	}
	defined, err := keywords.DefineFrequent(time.Now().Add(-definitionLookback), maxNewDefinitions)
	if err != nil {
		log.Printf("prewarm: keyword definitions: %v", err)
	}
	log.Printf("prewarm done in %s: %d syntheses ready, %d failed, %d keywords defined", time.Since(start).Round(time.Second), done, failed, defined)
}
