package service

import (
	"context"
	"errors"
	"testing"
	"todo_api/internal/models"
)

type fakeRepo struct {
	GetAllFunc            func(ctx context.Context, userID int, pag models.Pagination) ([]models.Task, int, error)
	GetByIDFunc           func(ctx context.Context, id, userID int) (models.Task, error)
	CreateFunc            func(ctx context.Context, t models.Task) (models.Task, error)
	UpdateFunc            func(ctx context.Context, id, userID int, t models.Task) (models.Task, error)
	DeleteFunc            func(ctx context.Context, id, userID int) error
	ExistsActiveTitleFunc func(ctx context.Context, userID int, title string) (bool, error)
}

func (f *fakeRepo) GetAll(ctx context.Context, userID int, pag models.Pagination) ([]models.Task, int, error) {
	return f.GetAllFunc(ctx, userID, pag)
}

func (f *fakeRepo) GetByID(ctx context.Context, id, userID int) (models.Task, error) {
	return f.GetByIDFunc(ctx, id, userID)
}

func (f *fakeRepo) Create(ctx context.Context, t models.Task) (models.Task, error) {
	return f.CreateFunc(ctx, t)
}

func (f *fakeRepo) Update(ctx context.Context, id, userID int, t models.Task) (models.Task, error) {
	return f.UpdateFunc(ctx, id, userID, t)
}

func (f *fakeRepo) Delete(ctx context.Context, id, userID int) error {
	return f.DeleteFunc(ctx, id, userID)
}

func (f *fakeRepo) ExistsActiveTitle(ctx context.Context, userID int, title string) (bool, error) {
	return f.ExistsActiveTitleFunc(ctx, userID, title)
}

func Test_Create_Duplicate(t *testing.T) {
	const wantUserID = 5
	const wantTitle = "Dinner"

	tests := []struct {
		name        string
		exists      bool
		wantErr     error
		wantCreated bool
	}{
		{
			name:        "duplicate_title",
			exists:      true,
			wantErr:     ErrDuplicateTitle,
			wantCreated: false,
		},
		{
			name:        "unique_title",
			exists:      false,
			wantErr:     nil,
			wantCreated: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			created := false
			repo := &fakeRepo{
				ExistsActiveTitleFunc: func(ctx context.Context, userID int, title string) (bool, error) {
					if userID != wantUserID {
						t.Errorf("got: %v, want: %v", userID, wantUserID)
					}
					if title != wantTitle {
						t.Errorf("got: %v, want: %v", title, wantTitle)
					}
					return tt.exists, nil
				},
				CreateFunc: func(ctx context.Context, mt models.Task) (models.Task, error) {
					if mt.UserID != wantUserID {
						t.Errorf("got: %v, want: %v", mt.UserID, wantUserID)
					}
					created = true
					return mt, nil
				},
			}

			svc := NewTaskService(repo)

			_, err := svc.Create(context.Background(), wantUserID, models.Task{Title: wantTitle})

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got: %v, want: %v", err, tt.wantErr)
			}

			if created != tt.wantCreated {
				t.Errorf("repo.Create called: %v, want: %v", created, tt.wantCreated)
			}
		})
	}
}

func Test_Create_RepoErrors(t *testing.T) {
	errDB := errors.New("db down")

	tests := []struct {
		name        string
		existsErr   error
		createErr   error
		wantErr     error
		wantCreated bool
	}{
		{
			name:        "exists_check_fails",
			existsErr:   errDB,
			wantErr:     errDB,
			wantCreated: false,
		},
		{
			name:        "create_fails",
			createErr:   errDB,
			wantErr:     errDB,
			wantCreated: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			created := false
			repo := &fakeRepo{
				ExistsActiveTitleFunc: func(ctx context.Context, userID int, title string) (bool, error) {
					return false, tt.existsErr
				},
				CreateFunc: func(ctx context.Context, mt models.Task) (models.Task, error) {
					created = true
					return models.Task{}, tt.createErr
				},
			}

			svc := NewTaskService(repo)

			_, err := svc.Create(context.Background(), 1, models.Task{Title: "Dinner"})

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got: %v, want: %v", err, tt.wantErr)
			}

			if created != tt.wantCreated {
				t.Errorf("repo.Create called: %v, want: %v", created, tt.wantCreated)
			}
		})
	}
}
