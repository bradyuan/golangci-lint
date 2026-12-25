//golangcitest:args -Eexhaustive
//golangcitest:config_path testdata/exhaustive_nil_case.yml
package testdata

type Event interface{ isEvent() }

type Created struct{}

func (*Created) isEvent() {}

type Deleted struct{}

func (*Deleted) isEvent() {}

func processEventWithoutNil(e Event) {
	switch e.(type) { // want "missing cases in type switch: nil"
	case *Created:
	case *Deleted:
	}
}

func processEventWithNil(e Event) {
	switch e.(type) {
	case nil:
	case *Created:
	case *Deleted:
	}
}
