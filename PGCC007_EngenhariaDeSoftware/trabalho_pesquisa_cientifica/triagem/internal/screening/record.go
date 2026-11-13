package screening

import "fmt"

type Record struct {
	Row        int      `json:"row"`
	DOI        string   `json:"doi"`
	Title      string   `json:"title"`
	ParsifalID string   `json:"parsifal_id,omitempty"`
	Comment    string   `json:"comment,omitempty"`
	Resolved   []string `json:"resolved_issues,omitempty"`
	Initial    Verdict  `json:"initial,omitzero"`
	Revision   Verdict  `json:"revision,omitzero"`
	Rule       Verdict  `json:"rule,omitzero"`
	Proposal   Verdict  `json:"proposal,omitzero"`
	Validation Verdict  `json:"validation,omitzero"`
	Consensus  Verdict  `json:"consensus,omitzero"`
}

func (record Record) With(role Role, verdict Verdict) (Record, error) {
	switch role {
	case RoleInitial:
		record.Initial = verdict
	case RoleRevision:
		record.Revision = verdict
	case RoleRule:
		record.Rule = verdict
	case RoleProposal:
		record.Proposal = verdict
	case RoleValidation:
		record.Validation = verdict
	case RoleConsensus:
		record.Consensus = verdict
	default:
		return Record{}, fmt.Errorf("set verdict: %w", ErrUnknownRole)
	}
	return record, nil
}

func (record Record) Verdict(role Role) Verdict {
	switch role {
	case RoleInitial:
		return record.Initial
	case RoleRevision:
		return record.Revision
	case RoleRule:
		return record.Rule
	case RoleProposal:
		return record.Proposal
	case RoleValidation:
		return record.Validation
	case RoleConsensus:
		return record.Consensus
	default:
		return Verdict{}
	}
}

func (record Record) Preliminary() Verdict {
	if !record.Rule.IsEmpty() {
		return record.Rule
	}
	if !record.Revision.IsEmpty() {
		return record.Revision
	}
	return record.Initial
}

func (record Record) Individual() Verdict {
	if !record.Validation.IsEmpty() {
		return record.Validation
	}
	return record.Preliminary()
}

func (record Record) Final() Verdict {
	if !record.Consensus.IsEmpty() {
		return record.Consensus
	}
	return record.Individual()
}
