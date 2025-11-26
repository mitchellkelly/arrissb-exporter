package html

import (
	"errors"

	"golang.org/x/net/html"
)

// this looks strange but is a pattern suggested by the Go team
// the issue that this strangness solves is it allows us to pass the interface as a non-pointer generic type
// this is required when we need to create a new HTMLUnmarshaler value in a function where we dont know what the concrete type is
// the reason for this is:
// 1. the UnmarshalHTML function needs to be implemented on a pointer type otherwise we can not change the implmenting types values from within the function
// 2. when we create a new HTMLUnmarshaler type (without knowing the concrete type) we have to have a non-pointer value
// or else we will create a nil pointer and get a nil pointer execption when we try to assign it a value
// https://go.googlesource.com/proposal/+/refs/heads/master/design/43651-type-parameters.md#pointer-method-example
type HTMLUnmarshaler[T any] interface {
	UnmarshalHTML(node html.Node) error
	*T
}

// unmarshalSelection accepts a query selection and unmarshals it into a generic HTMLUnmarshaler
// the generic params look a bit weird but are set up so that we can accept a non-pointer type so that we can create a new concrete value from it
// but also accept a pointer type implementing the HTMLUnmarshaler so that we can unmarshal into a new value of the type
func Unmarshal[T any, PT HTMLUnmarshaler[T]](nodes []*html.Node) ([]T, error) {
	var l []T
	var errs []error

	for _, n := range nodes {
		var v T
		var e = PT(&v).UnmarshalHTML(*n)
		if e == nil {
			l = append(l, T(v))
		} else {
			errs = append(errs, e)
		}
	}

	return l, errors.Join(errs...)
}

func NewParent(nodes []*html.Node) html.Node {
	var parent = html.Node{
		Type: html.ElementNode,
	}

	for _, node := range nodes {
		var newNode = *node
		newNode.Parent = nil
		newNode.PrevSibling = nil
		newNode.NextSibling = nil

		parent.AppendChild(&newNode)
	}

	return parent
}

// Siblings recurses through an html node to get a list of all of its siblings
func Siblings(node html.Node) []*html.Node {
	var ns = []*html.Node{
		&node,
	}

	if node.NextSibling != nil {
		ns = append(ns, Siblings(*node.NextSibling)...)
	}

	return ns
}

func Children(node html.Node) []*html.Node {
	if node.FirstChild == nil {
		return nil
	}

	return Siblings(*node.FirstChild)
}
