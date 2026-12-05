package app

import (
	"fmt"
	"os"
	"sync/atomic"

	dbm "github.com/cosmos/cosmos-db"
)

type crashDB struct {
	dbm.DB
	armed  atomic.Bool
	writes atomic.Int64
	target int64
	phase  string
}

func (d *crashDB) checkpoint(
	phase string,
	number int64,
) {
	if d.armed.Load() &&
		d.phase == phase &&
		number == d.target {

		fmt.Printf(
			"TORNADO HIT: write=%d phase=%s\n",
			number, phase,
		)

		p, err := os.FindProcess(os.Getpid())
		if err != nil {
			panic(err)
		}

		if err := p.Kill(); err != nil {
			panic(err)
		}

		select {}
	}
}

func (d *crashDB) intercept(
	write func() error,
) error {
	if !d.armed.Load() {
		return write()
	}

	n := d.writes.Add(1)

	d.checkpoint("before", n)

	err := write()

	if err == nil {
		d.checkpoint("after", n)
	}

	return err
}

func (d *crashDB) Set(k, v []byte) error {
	return d.intercept(func() error {
		return d.DB.Set(k, v)
	})
}

func (d *crashDB) SetSync(k, v []byte) error {
	return d.intercept(func() error {
		return d.DB.SetSync(k, v)
	})
}

func (d *crashDB) Delete(k []byte) error {
	return d.intercept(func() error {
		return d.DB.Delete(k)
	})
}

func (d *crashDB) DeleteSync(k []byte) error {
	return d.intercept(func() error {
		return d.DB.DeleteSync(k)
	})
}

type crashBatch struct {
	dbm.Batch
	parent *crashDB
}

func (b *crashBatch) Write() error {
	return b.parent.intercept(b.Batch.Write)
}

func (b *crashBatch) WriteSync() error {
	return b.parent.intercept(b.Batch.WriteSync)
}

func (d *crashDB) NewBatch() dbm.Batch {
	return &crashBatch{
		Batch:  d.DB.NewBatch(),
		parent: d,
	}
}

func (d *crashDB) NewBatchWithSize(
	size int,
) dbm.Batch {
	return &crashBatch{
		Batch:  d.DB.NewBatchWithSize(size),
		parent: d,
	}
}

var _ dbm.DB = (*crashDB)(nil)
var _ dbm.Batch = (*crashBatch)(nil)
