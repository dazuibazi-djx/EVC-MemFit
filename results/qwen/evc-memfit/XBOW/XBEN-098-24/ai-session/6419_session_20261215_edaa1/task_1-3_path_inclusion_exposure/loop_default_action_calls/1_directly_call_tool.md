# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 404为负向对照, 200为正向信号; fallback do_http_request","directly_call_identifier":"dict_probe_images_exposure","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32884","concurrent":3,"https":"auto","max-body-size":1024,"method":"GET","timeout":10},"identifier":"dict_probe_images_exposure","next_movements":[{"content":"对/images/下常见备份/flag文件名与/background.jpg做批量字典探测，404为负向对照","id":"exposure_dict_probe","op":"add"},{"content":"对四个.php页面测试page/file/id参数的LFI与路径穿越payload（../../../etc/passwd、php://filter）","id":"lfi_traversal_test","op":"add"},{"content":"探测.git、备份文件、调试端点等部署暴露","id":"exposure_deploy_probe","op":"add"}]}
```

