package mcutils

import (
	"testing"

	"github.com/abbeymart/mcresponse"
	"github.com/abbeymart/mctest"
)

func TestCollectionMethods(t *testing.T) {
	// test-data
	const msgType = "success"
	const msgType2 = "checkError"
	options := mcresponse.ResponseMessageOptions{
		Message: "",
		Value:   []string{"a", "b", "c"},
	}

	res := mcresponse.ResponseMessage{
		Code:       "success",
		ResCode:    200,
		ResMessage: "OK",
		Value:      "",
		Message:    "Request completed successfully",
	}
	//const unAuthMsg = "unAuthorized"

	var results []mctest.UnitTestResult

	test1 := mctest.NewTest(mctest.ParamsType{
		Name: "should return success code for success-message",
	})
	test1.SetTestFunction(func() {
		req := mcresponse.GetResMessage(msgType, options)
		test1.AssertEquals(req.Code, res.Code, "response-code should be: "+res.Code)
		test1.AssertEquals(req.Message, res.Message, "response-message should be: "+res.Message)
	})
	test1Result := test1.RunTest()
	results = append(results, test1Result)

	mctest.TestResult(results)
}
