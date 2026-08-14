package main

type colorStub struct{}

func (colorStub) SprintFunc() sprintFn {
	return func(args ...interface{}) string {
		if len(args) == 0 {
			return ""
		}
		return args[0].(string)
	}
}

var (
	strColor   colorStub
	braceColor colorStub
	bareColor  colorStub
	numColor   colorStub
	boolColor  colorStub
)
