package generation

type Code string

const (
	MissingInput             Code = "missing_required_input"
	InvalidValue             Code = "invalid_value"
	UnsafeEncoding           Code = "unsafe_encoding"
	ConflictingInput         Code = "conflicting_input"
	UnsupportedSerialization Code = "unsupported_serialization"
	InternalInvariant        Code = "internal_invariant"
	UnsupportedCapability    Code = "unsupported_capability"
	IneligibleOperation      Code = "ineligible_operation"
	InvalidConfig            Code = "invalid_config"
	InconsistentInput        Code = "inconsistent_input"
	LimitReached             Code = "limit_reached"
	StrategyLimitation       Code = "strategy_limitation"
)

// Diagnostic refers to normalized analysis by position. Site and Finding
// are one-based indexes into OperationAnalysis.Sites and Site.Diagnostics.
// Zero means unavailable. Only validated codes and fixed messages are safe for logging.
type Diagnostic struct {
	Code          Code
	Operation     Operation
	Site, Finding int
}

func (d Diagnostic) Message() string {
	switch d.Code {
	case MissingInput:
		return "A required request input is missing."
	case InvalidValue:
		return "The value violates the represented schema."
	case UnsafeEncoding:
		return "The input cannot be encoded safely."
	case ConflictingInput:
		return "Request inputs conflict."
	case UnsupportedSerialization:
		return "This request representation is outside the supported subset."
	case InternalInvariant:
		return "The prepared request metadata is inconsistent."
	case UnsupportedCapability:
		return "A capability is outside the supported subset."
	case IneligibleOperation:
		return "The operation has no eligible generation plan."
	case InvalidConfig:
		return "Check generation settings."
	case InconsistentInput:
		return "Check the normalized generation input."
	case LimitReached:
		return "A generation budget was exhausted."
	case StrategyLimitation:
		return "The strategy cannot cover this rule."
	default:
		return ""
	}
}

func (d Diagnostic) Validate() error {
	global := d.Operation == (Operation{})
	if d.Message() == "" || !global && !d.Operation.valid() ||
		d.Site < 0 || d.Site > maxRecords || d.Finding < 0 || d.Finding > maxFindings ||
		global && d.Site != 0 || d.Site == 0 && d.Finding != 0 {
		return ErrModel
	}
	switch d.Code {
	case UnsupportedCapability, IneligibleOperation, StrategyLimitation, MissingInput, InvalidValue, UnsafeEncoding, ConflictingInput, UnsupportedSerialization, InternalInvariant:
		if global {
			return ErrModel
		}
	case InvalidConfig:
		if !global {
			return ErrModel
		}
	}
	return nil
}
