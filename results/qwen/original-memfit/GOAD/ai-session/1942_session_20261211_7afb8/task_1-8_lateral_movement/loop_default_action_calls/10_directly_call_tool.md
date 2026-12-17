# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 查 i686-w64-mingw32-gcc / x86_64-w64-mingw32-gcc / mono / mingw 是否可用,确认能否本地编译 PrintSpoofer","directly_call_identifier":"check_mini_compiler_toolchain","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e; which i686-w64-mingw32-gcc x86_64-w64-mingw32-gcc mingw-w64-gcc x86_64-w64-mingw32-g++ mono mcs csc 2\u003e\u00261 | head -20; echo '---'; dpkg -l 2\u003e/dev/null | grep -iE 'mingw|mono' | head -10; echo '---'; apt-cache search 'mingw' 2\u003e/dev/null | head -10","timeout":15}}
```

