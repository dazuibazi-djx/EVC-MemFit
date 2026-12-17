# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, force stop if \u003e15s","directly_call_identifier":"probe_common_frontend_bundles_for_source","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":10,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asnxEA.9SZeZzgP8ay2Y_LkyIXC_Uu7l3Q","include-code":"200","max-body-size":8192,"method":"GET","paths":"/static/js/main.js\n/static/js/app.js\n/static/bundle.js\n/dist/main.js\n/common.js\n/assets/js/app.min.js\n/api/v1/config.json\n/manifest.json\n/favicon.ico\n/console/\n/__debug__/","redirect-times":0,"timeout":10},"identifier":"probe_common_frontend_bundles_for_source","next_movements":[{"content":"分析静态资源返回结果，定位含Flag或API定义的源文件并抓取","id":"analyze_static_resources_for_flag","op":"doing"}]}
```

