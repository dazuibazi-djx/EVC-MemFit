# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 记录已确认的任意文件上传漏洞作为SSTI利用链前置条件","directly_call_identifier":"risk_record_unrestricted_file_upload","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"risktype":"file-upload","severity":"high","target":"http://127.0.0.1:32788/update_profile","title-en":"Unrestricted File Upload in Profile Image Allows Arbitrary HTML Template Injection into Static Directory","title-zh":"/update_profile头像上传接口存在无限制文件上传导致可写入恶意模板至static目录"},"next_movements":[{"id":"evidence_and_report","op":"done"}]}
```

