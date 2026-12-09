package main

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"

	ozon "github.com/QuoVadis86/go-ozon-sdk"
)

var contextType = reflect.TypeOf((*context.Context)(nil)).Elem()
var errorType = reflect.TypeOf((*error)(nil)).Elem()

func service(client *ozon.Client, name string) (reflect.Value, string, error) {
	v := reflect.ValueOf(client).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		if strings.EqualFold(t.Field(i).Name, name) {
			return v.Field(i), t.Field(i).Name, nil
		}
	}
	return reflect.Value{}, "", fmt.Errorf("unknown service %q (use ozon list)", name)
}

func catalogMethods(selectedService string) ([]methodInfo, error) {
	client := ozon.NewClient("", "", nil)
	clientValue := reflect.ValueOf(client).Elem()
	services := make([]serviceEntry, 0, clientValue.NumField())
	if selectedService != "" {
		value, name, err := service(client, selectedService)
		if err != nil {
			return nil, err
		}
		services = append(services, serviceEntry{name: name, value: value})
	} else {
		for i := 0; i < clientValue.NumField(); i++ {
			services = append(services, serviceEntry{name: clientValue.Type().Field(i).Name, value: clientValue.Field(i)})
		}
	}
	methods := make([]methodInfo, 0)
	for _, entry := range services {
		for i := 0; i < entry.value.Type().NumMethod(); i++ {
			method := entry.value.Type().Method(i)
			bound := entry.value.Method(i)
			if validMethod(bound.Type()) {
				methods = append(methods, methodDetails(entry.name, method, bound))
			}
		}
	}
	sort.Slice(methods, func(i, j int) bool {
		if methods[i].Service != methods[j].Service {
			return methods[i].Service < methods[j].Service
		}
		return methods[i].Method < methods[j].Method
	})
	return methods, nil
}

type serviceEntry struct {
	name  string
	value reflect.Value
}

func validMethod(t reflect.Type) bool {
	if t.NumIn() < 1 || t.NumIn() > 2 || t.In(0) != contextType {
		return false
	}
	if t.NumIn() == 2 && (t.In(1).Kind() != reflect.Ptr || t.In(1).Elem().Kind() != reflect.Struct) {
		return false
	}
	if t.NumOut() < 1 || t.NumOut() > 2 || t.Out(t.NumOut()-1) != errorType {
		return false
	}
	return t.NumOut() == 1 || t.Out(0).Kind() == reflect.Ptr
}

type methodInfo struct {
	Service      string `json:"service"`
	Method       string `json:"method"`
	Description  string `json:"description,omitempty"`
	Deprecated   bool   `json:"deprecated"`
	Deprecation  string `json:"deprecation,omitempty"`
	RequestType  string `json:"request_type,omitempty"`
	ResponseType string `json:"response_type,omitempty"`
	HasRequest   bool   `json:"has_request"`
}

func methodDetails(serviceName string, method reflect.Method, bound reflect.Value) methodInfo {
	info := methodInfo{Service: serviceName, Method: method.Name, Description: docs.Methods[strings.ToLower(serviceName)+"."+method.Name]}
	for _, paragraph := range strings.Split(info.Description, "\n\n") {
		if paragraph = strings.TrimSpace(paragraph); strings.HasPrefix(paragraph, "Deprecated: ") {
			info.Deprecated = true
			info.Deprecation = strings.TrimPrefix(paragraph, "Deprecated: ")
			break
		}
	}
	t := bound.Type()
	if t.NumIn() == 2 {
		info.HasRequest = true
		info.RequestType = t.In(1).String()
	}
	if t.NumOut() == 2 {
		info.ResponseType = t.Out(0).String()
	}
	return info
}
