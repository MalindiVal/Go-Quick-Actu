package controllers

import (
	"log"
	"time"

	"goquickactu/topics"
)

// prewarmTrends is how many trending subjects get their synthesis written
// ahead of any visit. Each costs about a minute of the local model.
const prewarmTrends = 10

// PrewarmSyntheses writes ahead the syntheses visitors are most likely to
// open: the top trending subjects and every news type, over the last 24
// hours. Those whose articles did not change are skipped. Meant to run
// after each aggregation.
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
	log.Printf("prewarm done in %s: %d syntheses ready, %d failed", time.Since(start).Round(time.Second), done, failed)
}
