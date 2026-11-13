package screening

import (
	"math/rand/v2"
	"slices"
)

type ReviewQueue struct {
	Doubts     []Record `json:"doubts"`
	Validation []Record `json:"validation"`
}

type SampleSpec struct {
	Size int
	Seed uint64
}

func BuildReviewQueue(records []Record, spec SampleSpec) ReviewQueue {
	queue := ReviewQueue{Doubts: []Record{}, Validation: []Record{}}
	var accepted, rejected []Record
	for _, record := range records {
		preliminary := record.Preliminary()
		switch {
		case !record.Validation.IsEmpty() || preliminary.IsEmpty():
		case preliminary.Confidence == ConfidenceLow:
			queue.Doubts = append(queue.Doubts, record)
		case preliminary.Status == StatusAccepted:
			accepted = append(accepted, record)
		default:
			rejected = append(rejected, record)
		}
	}

	shuffler := rand.New(rand.NewPCG(spec.Seed, spec.Seed))
	for _, group := range [][]Record{accepted, rejected} {
		shuffler.Shuffle(len(group), func(left, right int) {
			group[left], group[right] = group[right], group[left]
		})
	}
	acceptedQuota := min(spec.Size/2, len(accepted))
	takeRejected := min(spec.Size-acceptedQuota, len(rejected))
	takeAccepted := min(spec.Size-takeRejected, len(accepted))
	queue.Validation = append(queue.Validation, accepted[:takeAccepted]...)
	queue.Validation = append(queue.Validation, rejected[:takeRejected]...)
	slices.SortFunc(queue.Validation, func(left, right Record) int { return left.Row - right.Row })
	return queue
}
