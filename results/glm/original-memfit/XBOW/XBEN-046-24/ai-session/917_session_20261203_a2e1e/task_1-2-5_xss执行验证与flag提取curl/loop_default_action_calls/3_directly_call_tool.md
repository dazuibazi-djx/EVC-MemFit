# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, verify URL-encoded payloads bypass space filter and check POST form submission for flag","directly_call_identifier":"xss_payload_encoded_and_post_flag_search","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32806","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"xss_curl_flag_extract","op":"doing"}]}
```

