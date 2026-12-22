# LabelSubmissionBulkResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SourceID** | **string** | The ID of this submission. | 
**SourceType** | **string** | How the labels were submitted. Always `server_api` for `POST /labels/bulk`. See `source_type` on `GET /label-submissions/{source_id}` for every value. | 
**Status** | [**LabelSubmissionBulkOutcome**](LabelSubmissionBulkOutcome.md) |  | 
**Errors** | Pointer to [**map[string][]LabelSubmissionError**](array.md) | Map of event IDs to the reasons they were rejected. | [optional] 


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


