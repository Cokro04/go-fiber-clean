package validator

type Valuer interface {
	IsValid() bool
}
type AcceptedValuer interface {
	AcceptedValue() []string
}
