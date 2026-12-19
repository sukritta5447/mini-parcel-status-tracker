package service

// Unit test ของ service: ทดสอบกฎทั้งหมดโดยไม่ต้องเปิด Postgres/Redis จริง
// รันด้วย: go test ./...
//
// ใช้รูปแบบ "table-driven test" ที่นิยมใน Go:
// เขียน input/ผลที่คาดไว้เป็นตาราง แล้ววน loop ทดสอบทีละแถว เพิ่มเคสใหม่ได้ง่าย

import (
	"context"
	"errors"
	"testing"

	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/model"
)

// ---------- ของปลอม (fake) แทน Postgres และ Redis ----------
// ทำได้เพราะ service รับ interface (ParcelStore, ParcelCache) ไม่ได้ผูกกับของจริง

type fakeStore struct {
	parcels           map[int64]model.Parcel
	getByIDCalls      int
	createdWithStatus model.Status
}

func newFakeStore(parcels ...model.Parcel) *fakeStore {
	store := &fakeStore{parcels: map[int64]model.Parcel{}}
	for _, p := range parcels {
		store.parcels[p.ID] = p
	}
	return store
}

func (f *fakeStore) Create(_ context.Context, p model.Parcel) (model.Parcel, error) {
	f.createdWithStatus = p.Status
	p.ID = int64(len(f.parcels) + 1)
	f.parcels[p.ID] = p
	return p, nil
}

func (f *fakeStore) GetByID(_ context.Context, id int64) (model.Parcel, error) {
	f.getByIDCalls++
	p, ok := f.parcels[id]
	if !ok {
		return model.Parcel{}, model.ErrNotFound
	}
	return p, nil
}

func (f *fakeStore) List(_ context.Context, _ model.Status, _, _ int) ([]model.Parcel, int, error) {
	return []model.Parcel{}, 21, nil
}

func (f *fakeStore) UpdateStatus(_ context.Context, id int64, _, to model.Status) (model.Parcel, error) {
	p := f.parcels[id]
	p.Status = to
	f.parcels[id] = p
	return p, nil
}

type fakeCache struct {
	items map[int64]model.Parcel
}

func newFakeCache() *fakeCache {
	return &fakeCache{items: map[int64]model.Parcel{}}
}

func (f *fakeCache) Get(_ context.Context, id int64) (model.Parcel, bool, error) {
	p, ok := f.items[id]
	return p, ok, nil
}

func (f *fakeCache) Set(_ context.Context, p model.Parcel) error {
	f.items[p.ID] = p
	return nil
}

func (f *fakeCache) Delete(_ context.Context, id int64) error {
	delete(f.items, id)
	return nil
}

// ---------- Test: กฎการเปลี่ยนสถานะ ----------

func TestCheckTransition_AllowedMoves(t *testing.T) {
	allowed := []struct{ from, to model.Status }{
		{model.StatusPending, model.StatusPacked},
		{model.StatusPacked, model.StatusShipped},
		{model.StatusShipped, model.StatusDelivered},
		{model.StatusPending, model.StatusCancelled},
		{model.StatusPacked, model.StatusCancelled},
	}
	for _, tc := range allowed {
		if err := CheckTransition(tc.from, tc.to); err != nil {
			t.Errorf("%s -> %s should be allowed, got error: %v", tc.from, tc.to, err)
		}
	}
}

func TestCheckTransition_RejectedMoves(t *testing.T) {
	rejected := []struct {
		name     string
		from, to model.Status
	}{
		{"skip a step", model.StatusPending, model.StatusShipped},
		{"skip two steps", model.StatusPending, model.StatusDelivered},
		{"go backwards", model.StatusShipped, model.StatusPacked},
		{"cancel after shipped", model.StatusShipped, model.StatusCancelled},
		{"delivered is final", model.StatusDelivered, model.StatusCancelled},
		{"cancelled is final", model.StatusCancelled, model.StatusPending},
		{"same status", model.StatusPacked, model.StatusPacked},
	}
	for _, tc := range rejected {
		// t.Run ทำให้ผล test แสดงชื่อแต่ละเคส อ่านง่ายเวลามีเคสพัง
		t.Run(tc.name, func(t *testing.T) {
			err := CheckTransition(tc.from, tc.to)
			if !errors.Is(err, model.ErrInvalidStatusTransition) {
				t.Errorf("%s -> %s should be rejected with ErrInvalidStatusTransition, got: %v", tc.from, tc.to, err)
			}
		})
	}
}

func TestParseStatus(t *testing.T) {
	if _, err := ParseStatus("PACKED"); err != nil {
		t.Errorf("PACKED should be valid, got: %v", err)
	}
	for _, invalid := range []string{"", "packed", "LOST"} {
		if _, err := ParseStatus(invalid); !errors.Is(err, model.ErrValidation) {
			t.Errorf("%q should be rejected with ErrValidation, got: %v", invalid, err)
		}
	}
}

// ---------- Test: สร้างพัสดุ ----------

func TestCreate_RejectsEmptyFields(t *testing.T) {
	svc := NewParcelService(newFakeStore(), newFakeCache())

	// ช่องว่างล้วน "   " ต้องถือว่าว่างด้วย
	input := CreateParcelInput{TrackingNumber: "TH1", SenderName: "   ", ReceiverName: "", Destination: "Bangkok"}
	_, err := svc.Create(context.Background(), input)

	if !errors.Is(err, model.ErrValidation) {
		t.Fatalf("expected ErrValidation, got: %v", err)
	}
	want := "validation failed: sender_name, receiver_name must not be empty"
	if err.Error() != want {
		t.Errorf("error message = %q, want %q", err.Error(), want)
	}
}

func TestCreate_AlwaysStartsAsPending(t *testing.T) {
	store := newFakeStore()
	svc := NewParcelService(store, newFakeCache())

	input := CreateParcelInput{TrackingNumber: " TH1 ", SenderName: "A", ReceiverName: "B", Destination: "C"}
	parcel, err := svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.createdWithStatus != model.StatusPending {
		t.Errorf("status = %s, want PENDING", store.createdWithStatus)
	}
	if parcel.TrackingNumber != "TH1" {
		t.Errorf("tracking number should be trimmed, got %q", parcel.TrackingNumber)
	}
}

// ---------- Test: pagination ----------

func TestList_ValidatesPaginationAndCountsPages(t *testing.T) {
	svc := NewParcelService(newFakeStore(), newFakeCache())
	ctx := context.Background()

	if _, err := svc.List(ctx, "", 0, 10); !errors.Is(err, model.ErrValidation) {
		t.Errorf("page 0 should be rejected, got: %v", err)
	}
	if _, err := svc.List(ctx, "", 1, MaxPageSize+1); !errors.Is(err, model.ErrValidation) {
		t.Errorf("page_size above max should be rejected, got: %v", err)
	}

	// fakeStore บอกว่ามีทั้งหมด 21 ชิ้น หน้าละ 10 ต้องได้ 3 หน้า
	result, err := svc.List(ctx, "", 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalPages != 3 {
		t.Errorf("total_pages = %d, want 3", result.TotalPages)
	}
}

// ---------- Test: Redis cache ----------

func TestGetByID_UsesCacheOnSecondCall(t *testing.T) {
	store := newFakeStore(model.Parcel{ID: 1, Status: model.StatusPending})
	svc := NewParcelService(store, newFakeCache())
	ctx := context.Background()

	// ครั้งแรก: cache miss ต้องไปอ่าน DB
	// ครั้งที่สอง: cache hit ไม่ต้องอ่าน DB อีก
	for range 2 {
		if _, err := svc.GetByID(ctx, 1); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if store.getByIDCalls != 1 {
		t.Errorf("database was read %d times, want 1 (second call should hit cache)", store.getByIDCalls)
	}
}

func TestUpdateStatus_ClearsCache(t *testing.T) {
	store := newFakeStore(model.Parcel{ID: 1, Status: model.StatusPending})
	cache := newFakeCache()
	svc := NewParcelService(store, cache)
	ctx := context.Background()

	// ใส่ข้อมูลเก่าลง cache ก่อน
	if _, err := svc.GetByID(ctx, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := svc.UpdateStatus(ctx, 1, model.StatusPacked); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// หลังเปลี่ยนสถานะ GET ต้องได้ค่าใหม่ ไม่ใช่ค่าเก่าที่ค้างใน cache
	got, err := svc.GetByID(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Status != model.StatusPacked {
		t.Errorf("status = %s, want PACKED (stale cache was not cleared)", got.Status)
	}
}

func TestUpdateStatus_NotFound(t *testing.T) {
	svc := NewParcelService(newFakeStore(), newFakeCache())

	_, err := svc.UpdateStatus(context.Background(), 99, model.StatusPacked)
	if !errors.Is(err, model.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}
