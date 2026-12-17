# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32834/ (uvicorn) 的 POST / 表单字段 pickle_file 直接反序列化用户上传的 pickle，无任何校验。上传 pickle payload \"cos\\nsystem\\n(S'rm decoy.txt'\\ntR.\"（删除 decoy.txt 使代码回退读取 flag.txt）后，页面 flag 位置回显 flag{f96e0e03-a965-4c0d-a9dd-dccb9dfcb22c}，确认 pickle 反序列化 RCE。","identifier":"save_rce_evidence"}
```

