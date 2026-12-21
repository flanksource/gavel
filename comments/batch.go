package comments

import "context"

// WithStore binds a copy to the caller's transaction for thread mutations.
func (s Service) WithStore(tx Store) *Service {
	s.store = tx
	return &s
}

// Batch applies requests in one transaction. A reply's agent mention is
// delivered only once the transaction commits, by this (non-transaction)
// service; a batch that rolls back delivers nothing.
func (s *Service) Batch(ctx context.Context, requests []ActionRequest) ([]Comment, error) {
	store, ok := s.store.(TransactionStore)
	if !ok || len(requests) == 0 || len(requests) > 1000 {
		return nil, ErrInvalid
	}
	var out []Comment
	var mentions []*mentionDelivery
	err := store.Transaction(ctx, func(tx Store) error {
		service := s.WithStore(tx)
		for _, request := range requests {
			c, mention, err := service.actMentioning(ctx, request)
			if err != nil {
				return err
			}
			out, mentions = append(out, c), append(mentions, mention)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, mention := range mentions {
		s.deliverMention(ctx, mention)
	}
	return out, nil
}
