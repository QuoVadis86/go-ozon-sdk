package beta

import "encoding/json"

// UnmarshalJSON accepts the old numeric FBP status and the current text status.
func (posting *PostingV1GetFbpPostingResponsePosting) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	status := fields["status"]
	delete(fields, "status")
	other, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	type plain PostingV1GetFbpPostingResponsePosting
	var decoded plain
	if err := json.Unmarshal(other, &decoded); err != nil {
		return err
	}
	if len(status) > 0 {
		if status[0] == '"' {
			if err := json.Unmarshal(status, &decoded.StatusText); err != nil {
				return err
			}
		} else if err := json.Unmarshal(status, &decoded.Status); err != nil {
			return err
		}
	}
	*posting = PostingV1GetFbpPostingResponsePosting(decoded)
	return nil
}

func (posting PostingV1GetFbpPostingResponsePosting) MarshalJSON() ([]byte, error) {
	type plain PostingV1GetFbpPostingResponsePosting
	encoded, err := json.Marshal(plain(posting))
	if err != nil || posting.StatusText != "" || posting.Status == 0 {
		return encoded, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, err
	}
	status, err := json.Marshal(posting.Status)
	if err != nil {
		return nil, err
	}
	fields["status"] = status
	return json.Marshal(fields)
}
