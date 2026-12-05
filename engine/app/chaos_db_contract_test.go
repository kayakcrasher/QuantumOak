package app

import (
	"testing"

	dbm "github.com/cosmos/cosmos-db"
)

func TestChaosDBContract(t *testing.T) {
	d := &crashDB{
		DB:     dbm.NewMemDB(),
		target: 100,
		phase:  "before",
	}
	defer d.Close()

	if err := d.Set(
		[]byte("baseline"),
		[]byte("safe"),
	); err != nil {
		t.Fatal(err)
	}

	if d.writes.Load() != 0 {
		t.Fatal("unarmed injector counted writes")
	}

	d.armed.Store(true)

	if err := d.SetSync(
		[]byte("direct"),
		[]byte("committed"),
	); err != nil {
		t.Fatal(err)
	}

	b := d.NewBatch()
	defer b.Close()

	if err := b.Set(
		[]byte("batch"),
		[]byte("committed"),
	); err != nil {
		t.Fatal(err)
	}

	if err := b.WriteSync(); err != nil {
		t.Fatal(err)
	}

	sized := d.NewBatchWithSize(128)
	defer sized.Close()

	if err := sized.Set(
		[]byte("sized"),
		[]byte("committed"),
	); err != nil {
		t.Fatal(err)
	}

	if err := sized.Write(); err != nil {
		t.Fatal(err)
	}

	if err := d.DeleteSync(
		[]byte("direct"),
	); err != nil {
		t.Fatal(err)
	}

	if d.writes.Load() != 4 {
		t.Fatal("incorrect intercepted write count",
			d.writes.Load())
	}

	value, err := d.Get([]byte("batch"))
	if err != nil || string(value) != "committed" {
		t.Fatal("adapter changed database behavior")
	}

	d.armed.Store(false)

	if err := d.Delete(
		[]byte("baseline"),
	); err != nil {
		t.Fatal(err)
	}

	if d.writes.Load() != 4 {
		t.Fatal("disarmed injector counted writes")
	}

	t.Log("PASS: crash injection adapter")
}
