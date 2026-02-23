package streamdeckmanager

type IncorrectDimensionsError struct {
	ExpectedDimensions ScreenDimensions
	ActualDimensions   ScreenDimensions
}

func (e IncorrectDimensionsError) Error() string {
	return "Incorrect dimensions: expected " + e.ExpectedDimensions.String() + ", got " + e.ActualDimensions.String()
}
