package validator

type Error struct {
	Field  string
	Detail string
}

type Validator struct {
	Errors []Error
}

func New() *Validator { return &Validator{} }

func (v *Validator) Valid() bool { return len(v.Errors) == 0 }

func (v *Validator) AddError(field, detail string) {
	for _, e := range v.Errors {
		if e.Field == field {
			return // keep only the first error per field
		}
	}
	v.Errors = append(v.Errors, Error{Field: field, Detail: detail})
}

func (v *Validator) Check(ok bool, field, detail string) {
	if !ok {
		v.AddError(field, detail)
	}
}
