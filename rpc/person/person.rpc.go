package person

import (
	"context"

	"github.com/nerdynz/datastore"
	base "github.com/nerdynz/skeleton/rpc/base"
	twirp "github.com/twitchtv/twirp"
)

type PersonServer struct {
	datastore    *datastore.Datastore
	personHelper *PersonHelper
}

func NewServer(datastore *datastore.Datastore) TwirpServer {
	return NewPersonRPCServer(&PersonServer{
		datastore:    datastore,
		personHelper: newPersonHelper(datastore),
	})
}

func (s *PersonServer) SavePerson(ctx context.Context, person *Person) (*Person, error) {
	err := s.personHelper.Save(ctx, person)
	if err != nil {
		return nil, twirp.InternalErrorWith(err)
	}
	return person, nil
}

func (s *PersonServer) LoadPerson(ctx context.Context, lookup *base.Lookup) (*Person, error) {
	person, err := s.personHelper.Load(ctx, lookup.Ulid)
	if err != nil {
		return nil, twirp.InternalErrorWith(err)
	}
	return person, err
}

func (s *PersonServer) LoadPeople(ctx context.Context, lookup *base.Lookup) (*ManyPeople, error) {
	people, err := s.personHelper.All(ctx)
	if err != nil {
		return nil, twirp.InternalErrorWith(err)
	}
	return &ManyPeople{
		People: people,
	}, err
}

func (s *PersonServer) PagedPeople(ctx context.Context, pagedInfo *base.PagedInfo) (*PeoplePaged, error) {
	pagedData, err := s.personHelper.PagedBy(ctx, pagedInfo.PageNumber, pagedInfo.Limit, pagedInfo.OrderBy, pagedInfo.Direction.String(), pagedInfo.Search)
	if err != nil {
		return nil, twirp.NewError(twirp.Malformed, err.Error())
	}
	return pagedData, nil
}

func (s *PersonServer) DeletePerson(ctx context.Context, lookup *base.Lookup) (*base.Deleted, error) {
	isDeleted, err := s.personHelper.Delete(ctx, lookup.Ulid)
	if err != nil {
		return nil, twirp.InternalErrorWith(err)
	}
	return &base.Deleted{
		IsDeleted: isDeleted,
	}, nil
}
