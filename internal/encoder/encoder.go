package encoder

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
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

func (e *Encoder) encode(writer io.Writer, data interface{}) {
	rType := reflect.TypeOf(data)
	rValue := reflect.ValueOf(data)

	// Traverse through all the fields of a struct.
	if rType.Kind() == reflect.Slice {
		sliceLen := rValue.Len()
		for j := range sliceLen {
			v := rValue.Index(j)
			kind := v.Type().Kind()
			switch kind {
			case reflect.Uint8:
				binary.Write(writer, binary.BigEndian, uint8(v.Uint()))
			case reflect.Uint16:
				fmt.Printf("uint16: %x\n", v.Uint)
				binary.Write(writer, binary.BigEndian, uint16(v.Uint()))
			case reflect.Uint32:
				binary.Write(writer, binary.BigEndian, uint32(v.Uint()))
			case reflect.Uint64:
				binary.Write(writer, binary.BigEndian, uint64(v.Uint()))
			case reflect.Struct:
				for ii := 0; ii < v.Type().NumField(); ii++ {
					value2 := v.Field(ii)
					kind2 := value2.Kind()
					switch kind2 {
					case reflect.Uint8:
						binary.Write(writer, binary.BigEndian, uint8(value2.Uint()))
					case reflect.Slice:
						// binary.Write(writer, binary.BigEndian, uint8(value2.Uint()))

						sliceLen2 := value2.Len()
						for k := range sliceLen2 {
							v := value2.Index(k)
							kind3 := v.Type().Kind()
							switch kind3 {
							case reflect.Uint8:
								binary.Write(writer, binary.BigEndian, uint8(v.Uint()))
							}
						}
					}
				}
			}
		}
	}
	if rType.Kind() == reflect.Struct {
		for i := 0; i < rType.NumField(); i++ {
			value := rValue.Field(i)
			vKind := value.Kind()
			switch vKind {
			case reflect.Uint8:
				binary.Write(writer, binary.BigEndian, uint8(value.Uint()))
			case reflect.Uint16:
				fmt.Printf("uint16: %x\n", uint16(value.Uint()))
				if value.Uint() == 49 {
					binary.Write(writer, binary.LittleEndian, uint16(value.Uint()))
					continue
				}
				binary.Write(writer, binary.BigEndian, uint16(value.Uint()))
			case reflect.Uint32:
				binary.Write(writer, binary.BigEndian, uint32(value.Uint()))
			case reflect.Uint64:
				binary.Write(writer, binary.BigEndian, uint64(value.Uint()))
			case reflect.Slice:
				sliceLen := value.Len()
				for j := range sliceLen {
					v := value.Index(j)
					kind := v.Type().Kind()
					switch kind {
					case reflect.Uint8:
						binary.Write(writer, binary.BigEndian, uint8(v.Uint()))
					case reflect.Uint16:
						binary.Write(writer, binary.LittleEndian, uint16(v.Uint()))
					case reflect.Uint32:
						binary.Write(writer, binary.BigEndian, uint32(v.Uint()))
					case reflect.Uint64:
						binary.Write(writer, binary.BigEndian, uint64(v.Uint()))
					case reflect.Struct:
						for ii := 0; ii < v.Type().NumField(); ii++ {
							value2 := v.Field(ii)
							kind2 := value2.Kind()
							switch kind2 {
							case reflect.Uint8:
								binary.Write(writer, binary.BigEndian, uint8(value2.Uint()))
							case reflect.Slice:
								// binary.Write(writer, binary.BigEndian, uint8(value2.Uint()))

								sliceLen2 := value2.Len()
								for k := range sliceLen2 {
									v := value2.Index(k)
									kind3 := v.Type().Kind()
									switch kind3 {
									case reflect.Uint8:
										binary.Write(writer, binary.BigEndian, uint8(v.Uint()))
									}
								}
							}
						}
					}
				}
			}
		}
	}
}

func (e *Encoder) Encode(data interface{}) error {
	e.encode(e.writer, data)
	return nil
}

func (e *Encoder) Encoded() []byte {
	return e.writer.Bytes()
}

func (e *Encoder) Size(data interface{}) int {
	buf := new(bytes.Buffer)
	e.encode(buf, data)

	//fmt.Printf("Sizing: %+v, encoded: %+v, size: %d\n", data, buf.Bytes(), buf.Len())
	return buf.Len()
}
