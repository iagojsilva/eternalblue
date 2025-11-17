package encoder

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
)

type Encoder struct {
	writer *bytes.Buffer
}

func NewEncoder() *Encoder {
	return &Encoder{
		writer: new(bytes.Buffer),
	}
}

func (e *Encoder) Encode(data interface{}) error {
	fmt.Printf("data: %+v\n", data)
	rType := reflect.TypeOf(data)
	rValue := reflect.ValueOf(data)

	// Traverse through all the fields of a struct.
	if rType.Kind() == reflect.Struct {
		for i := 0; i < rType.NumField(); i++ {
			value := rValue.Field(i)
			vKind := value.Kind()
			switch vKind {
			case reflect.Uint8:
				binary.Write(e.writer, binary.BigEndian, uint8(value.Uint()))
			case reflect.Uint16:
				binary.Write(e.writer, binary.BigEndian, uint16(value.Uint()))
			case reflect.Uint32:
				binary.Write(e.writer, binary.BigEndian, uint32(value.Uint()))
			case reflect.Uint64:
				binary.Write(e.writer, binary.BigEndian, uint64(value.Uint()))
			case reflect.Slice:
				sliceLen := value.Len()
				fmt.Printf("len: %d, slice: %+v\n", sliceLen, value)
				for j := range sliceLen {
					v := value.Index(j)
					kind := v.Type().Kind()
					switch kind {
					case reflect.Uint8:
						binary.Write(e.writer, binary.BigEndian, uint8(v.Uint()))
					case reflect.Uint16:
						binary.Write(e.writer, binary.BigEndian, uint16(v.Uint()))
					case reflect.Uint32:
						binary.Write(e.writer, binary.BigEndian, uint32(v.Uint()))
					case reflect.Uint64:
						binary.Write(e.writer, binary.BigEndian, uint64(v.Uint()))
					}

				}
			}
		}
	}
	return nil
}

func (e *Encoder) Encoded() []byte {
	return e.writer.Bytes()
}

func (e *Encoder) Size(data interface{}) int {
	buf := new(bytes.Buffer)
	rType := reflect.TypeOf(data)
	rValue := reflect.ValueOf(data)

	// Traverse through all the fields of a struct.
	if rType.Kind() == reflect.Struct {
		for i := 0; i < rType.NumField(); i++ {
			value := rValue.Field(i)
			vKind := value.Kind()
			switch vKind {
			case reflect.Uint8:
				binary.Write(buf, binary.BigEndian, uint8(value.Uint()))
			case reflect.Uint16:
				binary.Write(buf, binary.BigEndian, uint16(value.Uint()))
			case reflect.Uint32:
				binary.Write(buf, binary.BigEndian, uint32(value.Uint()))
			case reflect.Uint64:
				binary.Write(buf, binary.BigEndian, uint64(value.Uint()))
			case reflect.Slice:
				sliceLen := value.Len()
				fmt.Printf("len: %d, slice: %+v\n", sliceLen, value)
				for j := range sliceLen {
					v := value.Index(j)
					kind := v.Type().Kind()
					switch kind {
					case reflect.Uint8:
						binary.Write(buf, binary.BigEndian, uint8(v.Uint()))
					case reflect.Uint16:
						binary.Write(buf, binary.BigEndian, uint16(v.Uint()))
					case reflect.Uint32:
						binary.Write(buf, binary.BigEndian, uint32(v.Uint()))
					case reflect.Uint64:
						binary.Write(buf, binary.BigEndian, uint64(v.Uint()))
					}

				}
			}
		}
	}
	return buf.Len()
}
