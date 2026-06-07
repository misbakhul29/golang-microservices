package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

type ResponseFormat struct {
	Code    int             `json:"code"`
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

type CustomMarshaler struct {
	m *runtime.JSONPb
}

func NewCustomMarshaler() *CustomMarshaler {
	return &CustomMarshaler{
		m: &runtime.JSONPb{
			MarshalOptions: protojson.MarshalOptions{
				UseProtoNames:   true,
				EmitUnpopulated: true,
			},
			UnmarshalOptions: protojson.UnmarshalOptions{
				DiscardUnknown: true,
			},
		},
	}
}

func (c *CustomMarshaler) Marshal(v interface{}) ([]byte, error) {
	dataBytes, err := c.m.Marshal(v)
	if err != nil {
		return nil, err
	}

	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(dataBytes, &rawMap); err == nil {
		if len(rawMap) == 1 {
			for _, val := range rawMap {
				dataBytes = val
				break
			}
		} else if len(rawMap) == 0 {
			dataBytes = []byte("{}")
		}
	}

	response := ResponseFormat{
		Code:    http.StatusOK,
		Status:  "OK",
		Message: "Success",
		Data:    dataBytes,
	}

	return json.Marshal(response)
}

func (c *CustomMarshaler) Unmarshal(data []byte, v interface{}) error {
	return c.m.Unmarshal(data, v)
}

func (c *CustomMarshaler) NewDecoder(r io.Reader) runtime.Decoder {
	return c.m.NewDecoder(r)
}

func (c *CustomMarshaler) NewEncoder(w io.Writer) runtime.Encoder {
	return c.m.NewEncoder(w)
}

func (c *CustomMarshaler) ContentType(v interface{}) string {
	return c.m.ContentType(v)
}

func CustomErrorHandler(
	ctx context.Context,
	mux *runtime.ServeMux,
	marshaler runtime.Marshaler,
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	httpStatus := runtime.HTTPStatusFromCode(status.Code(err))

	response := ResponseFormat{
		Code:    httpStatus,
		Status:  "ERROR",
		Message: status.Convert(err).Message(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	json.NewEncoder(w).Encode(response)
}
