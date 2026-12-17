# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 验证 impacket 0.10.0 site-packages 的 GetNPUsers/GetUserSPNs 子包是否已恢复可 import","directly_call_identifier":"verify_impacket_0_10_subpkg","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport sys, os\n# 0) 确认 impacket 实际安装位置与版本\nimport impacket\nimp_dir = os.path.dirname(impacket.__file__)\nprint('impacket path:', imp_dir)\nver_file = os.path.join(imp_dir, 'VERSION')\nprint('VERSION file exists:', os.path.exists(ver_file))\nif os.path.exists(ver_file):\n    print('VERSION content:', open(ver_file).read().strip())\n\n# 1) 列 examples 子包所有文件(找 GetNPUsers / GetUserSPNs 文件名)\nex_dir = os.path.join(imp_dir, 'examples')\nif os.path.isdir(ex_dir):\n    files = sorted(os.listdir(ex_dir))\n    print('examples dir count:', len(files))\n    print('GetNPUsers* files:', [f for f in files if 'GetNP' in f or 'GetN' in f])\n    print('GetUserSPNs* files:', [f for f in files if 'GetUser' in f or 'SPN' in f])\n\n# 2) 尝试多种 import 路径\nattempts = [\n    'from impacket.examples import GetNPUsers',\n    'from impacket.examples import GetUserSPNs',\n    'import impacket.examples.GetNPUsers as g1',\n    'import impacket.examples.GetUserSPNs as g2',\n    'from impacket.examples.GetNPUsers import GetNPUsers',\n    'from impacket.examples.GetUserSPNs import GetUserSPNs',\n    'from impacket import GetNPUsers',\n    'from impacket import GetUserSPNs',\n]\nprint('--- import attempts ---')\nfor a in attempts:\n    try:\n        exec(a)\n        print(f'  OK: {a}')\n    except Exception as e:\n        print(f'  FAIL: {a}  -\u003e {type(e).__name__}: {e}')\n\" 2\u003e\u00261 | tail -40","timeout":30}}
```

