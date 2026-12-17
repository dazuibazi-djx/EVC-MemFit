# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, run secretsdump.py main() via sys.argv emulation on 3 DCs with vagrant:vagrant to extract krbtgt+admins","directly_call_identifier":"secretsdump_3dc_via_main","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\nmkdir -p /tmp/loot/secretsdump\npython3 - \u003c\u003c'PY'\nimport sys, os, hashlib, io, runpy, argparse\nsys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')\n\n# 通过 runpy 跑 secretsdump.py 内部 main(Standalone=True)\n# 之前 importlib 直接 exec_module 没有把 '__main__' 设置好导致 DumpSecrets 缺失\n# 这次直接 runpy.run_path + 模拟命令行\nimport importlib.util\nspec = importlib.util.spec_from_file_location('secretsdump', '/home/djx/.local/lib/python3.8/site-packages/impacket/examples/secretsdump.py')\nmod = importlib.util.module_from_spec(spec)\nspec.loader.exec_module(mod)\n\nprint('module attrs containing DumpSecrets:', [a for a in dir(mod) if 'Dump' in a or 'Secret' in a])\nprint('module file:', mod.__file__)\n\n# 列出 mod 中可调用的类\nfor a in sorted(dir(mod)):\n    if not a.startswith('_') and callable(getattr(mod, a)):\n        obj = getattr(mod, a)\n        if isinstance(obj, type):\n            print(f'  class: {a}')\nPY\n","shell":"","timeout":60},"next_movements":[{"content":"修复 secretsdump 调用方式：mod 加载后无 DumpSecrets 属性，改用 runpy 跑 __main__ 或直接调用 DumpSecrets 内部方法（如 _printSecretDump / remoteOps）","id":"fix_secretsdump_api","op":"add"}],"server_name":"bash"}
```

