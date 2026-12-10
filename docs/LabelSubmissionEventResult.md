# LabelSubmissionEventResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SourceId** | **string** | The ID of this submission. | 
**SourceType** | **string** | How the labels were submitted. Always `server_api` for `POST /labels`. See `source_type` on `GET /label-submissions/{source_id}` for every value. | 
**EventID** | **string** | The event ID that was labelled. | 
**Status** | [**LabelSubmissionEventOutcome**](LabelSubmissionEventOutcome.md) |  | 
**Errors** | Pointer to [**[]LabelSubmissionError**](LabelSubmissionError.md) | The reasons the labels were rejected. Omitted unless `status` is `rejected`. | [optional] 


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


