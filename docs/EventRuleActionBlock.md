# EventRuleActionBlock

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RulesetID** | **string** | The ID of the evaluated ruleset. | 
**RulesetUpdatedAt** | Pointer to **string** | When the ruleset was last updated in the Dashboard, as an RFC 3339 timestamp in UTC with millisecond precision. Ruleset updates take effect asynchronously, so a recently updated ruleset may still use its previous configuration for a short time. | [optional] 
**RuleID** | Pointer to **string** | The ID of the rule that matched the identification event. | [optional] 
**RuleExpression** | Pointer to **string** | The expression of the rule that matched the identification event. | [optional] 
**Type** | [**RuleActionType**](RuleActionType.md) |  | 
**StatusCode** | Pointer to **int32** | A valid HTTP status code. | [optional] 
**Headers** | Pointer to [**[]RuleActionHeaderField**](RuleActionHeaderField.md) | A list of headers to send. | [optional] 
**Body** | Pointer to **string** | The response body to send to the client. | [optional] 


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


