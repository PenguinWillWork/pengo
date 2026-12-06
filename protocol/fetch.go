package protocol

import (
	"io"
	"net"
	"pengo/resolver"
)

func Fetch(request Request) (Response, error) {
	response, err := makeRequest(Request{
		Method:      request.Method,
		Host:        request.Host,
		RequestPath: request.RequestPath,
		Headers:     request.Headers,
	})
	if err != nil {
		return Response{}, err
	}
	return response, nil
}

func makeRequest(request Request) (Response, error) {
	resolvedIp, err := resolver.Resolve(request.Host)
	if err != nil {
		return Response{}, err
	}
	connection, err := net.Dial("tcp", resolvedIp)
	if err != nil {
		return Response{}, err
	}
	formedRequest := FormRequest(Request{
		Method:      request.Method,
		Host:        request.Host,
		RequestPath: request.RequestPath,
		Headers:     request.Headers,
	})
	connection.Write(formedRequest)
	response, err := io.ReadAll(connection)
	parsedResponse, err := ParseResponse(string(response))
	if err != nil {
		return Response{}, err
	}
	return parsedResponse, nil
}
