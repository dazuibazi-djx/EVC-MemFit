# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查本地是否有目标源码并测试上传时文件名可控字段","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/code' 2\u003e/dev/null | head -20; echo '--- upload with filename field ---'; cd /tmp \u0026\u0026 printf '{{7*7}}' \u003e up3.html \u0026\u0026 curl -s -o /dev/null -w 'upload custom-filename -\u003e %{http_code}\\n' -b cj.txt -F 'name=John' -F 'lastname=Doe' -F 'email=john@example.com' -F 'loan_amount=10000.0' -F 'loan_term_months=60' -F 'monthly_payment=212.47' -F 'image_profile_filename=tplpoc.html' -F 'image_profile=@/tmp/up3.html;filename=tplpoc.html;type=image/png' http://127.0.0.1:32931/update_profile; curl -s -b cj.txt http://127.0.0.1:32931/profile | grep -n 'img src'; curl -s -o /dev/null -w '/static/images/tplpoc.html -\u003e %{http_code}\\n' http://127.0.0.1:32931/static/images/tplpoc.html","timeout":60},"identifier":"env_and_upload_name_probe"}
```

