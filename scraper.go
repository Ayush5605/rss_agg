package main

import (
	"time"
	"log"
	

	database"github.com/Ayush5605/rss_agg/internal/database"
)

func startScraping(
	db *database.Queries,
	concurrency int,
	timeBetweenRequest time.Duration,
){
	log.Printf("Scrapping on %v goroutines every %s duration",concurrency,timeBetweenRequest)
	ticker :=time.NewTicker(timeBetweenRequest)
	for ; ; <-ticker.C{
		
	}

}