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
		Auth:        request.Auth,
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
		Method:      request.Method,      //GET
		Host:        request.Host,        //example.com
		RequestPath: request.RequestPath, // /index
		Headers:     request.Headers,     // ["header1: value1", "header2: value2"]
		Auth:        request.Auth,        // &PebbleAuth{PublicKey: "abc123", Timestamp: 1234567890, Nonce: "123456", Signature: "def456"}
	})
	connection.Write(formedRequest)
	response, err := io.ReadAll(connection)
	parsedResponse, err := ParseResponse(string(response))
	if err != nil {
		return Response{}, err
	}
	return parsedResponse, nil
}
