# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when custom plugin routes or non-standard plugin readme files are discovered from REST API response","directly_call_identifier":"wp_plugin_enum_from_rest","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32800","concurrent":5,"max-body-size":8192,"paths":"\u003c|TOOL_PARAM_paths_rgqf|\u003e\n/wp-json/wp/v2/plugins\n/wp-content/plugins/duplicator/readme.txt\n/wp-content/plugins/file-manager/readme.txt\n/wp-content/plugins/all-in-one-wp-migration/readme.txt\n/wp-content/plugins/wp-file-manager/readme.txt\n/wp-content/plugins/woocommerce/readme.txt\n/wp-content/plugins/elementor/readme.txt\n\u003c|TOOL_PARAM_paths_END_rgqf|\u003e","redirect-times":0,"timeout":10}}
```

