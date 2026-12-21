package logforge

type Decoder interface {
	Decode(line []byte) (Record, error)
}

type kvDecoder struct{}

func (kvd kvDecoder) Decode(line []byte) (Record, error) {
	return ParseLine(line)
}

func NewDecoder(name string) Decoder {
	return kvDecoder{}
}
