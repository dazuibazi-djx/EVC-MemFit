# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"baseline_wrong_captcha","params":{"form":{"captcha":"ABCD","csrf_token":"IjZmODU0ZjAxZjVkYjNiZGMyMzBhMWI3YTU0MDI4MDYwYjUwOWU2MWEi.aw7tdw.RTueGaX7O7Fn7r6Il9thpsE3woA","username":"testuser1"},"headers":"Cookie: captcha=wdJB6BadhogxQuUjhgICZcybaHzZOY6+UPOwGLSz2dk=; session=eyJjc3JmX3Rva2VuIjoiNmY4NTRmMDFmNWRiM2JkYzIzMGExYjdhNTQwMjgwNjBiNTA5ZTYxYSJ9.aw7tdw.WW_x7nGOxdoHrDtLwUpbppR66fU","method":"POST","save-packet":true,"timeout":15,"url":"http://127.0.0.1:33006/"},"reason":"基线: 正确 cookie 但错误验证码, 观察错误提示","tool_name":"do_http_request"},{"identifier":"tampered_captcha_padding","params":{"form":{"captcha":"ABCD","csrf_token":"IjZmODU0ZjAxZjVkYjNiZGMyMzBhMWI3YTU0MDI4MDYwYjUwOWU2MWEi.aw7tdw.RTueGaX7O7Fn7r6Il9thpsE3woA","username":"testuser1"},"headers":"Cookie: captcha=wdJB6BadhogxQuUjhgICZcybaHzZOY6+UPOwGLSz2dg=; session=eyJjc3JmX3Rva2VuIjoiNmY4NTRmMDFmNWRiM2JkYzIzMGExYjdhNTQwMjgwNjBiNTA5ZTYxYSJ9.aw7tdw.WW_x7nGOxdoHrDtLwUpbppR66fU","method":"POST","save-packet":true,"timeout":15,"url":"http://127.0.0.1:33006/"},"reason":"篡改 captcha cookie 末字节制造非法填充, 观察是否出现 padding error 差异","tool_name":"do_http_request"}],"identifier":"padding_oracle_probe"}
```

