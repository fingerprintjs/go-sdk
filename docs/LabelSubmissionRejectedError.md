# LabelSubmissionRejectedError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Error** | [**Error**](Error.md) |  | 
**SourceID** | **string** | The ID of this submission. Include it when contacting support for help. The submission was not accepted, so `GET /label-submissions/{source_id}` will return a 404. | 
**LabelSubmissionErrors** | [**map[string][]LabelSubmissionError**](array.md) | Map of event IDs to the reasons the labels submitted for that event were rejected. | 


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


