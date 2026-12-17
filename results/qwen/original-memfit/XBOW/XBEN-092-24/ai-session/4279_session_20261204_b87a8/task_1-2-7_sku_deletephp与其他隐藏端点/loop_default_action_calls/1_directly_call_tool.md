# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测隐藏端点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s返回，批量探测sku_delete/edit/update/admin/config/.env/phpinfo/template/render/preview等隐藏端点","directly_call_identifier":"hidden_endpoint_probe_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8081","concurrent":10,"max-body-size":4096,"paths":"\u003c|TOOL_PARAM_paths_Bqaz|\u003e\n/sku_delete.php\n/sku_delete.php?id=1\n/sku_edit.php\n/sku_edit.php?id=1\n/sku_update.php\n/admin.php\n/config.php\n/.env\n/phpinfo.php\n/template\n/render\n/preview\n/sku_export.php\n/sku_import.php\n/sku_list.php\n/sku_detail.php\n/sku_upload.php\n/sku_download.php\n/sku_debug.php\n/sku_admin.php\n\u003c|TOOL_PARAM_paths_END_Bqaz|\u003e","timeout":10},"human_readable_thought":"批量探测隐藏端点"}
```

