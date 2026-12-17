# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"在 haproxy 容器内部署原始套接字嗅探器，准备抓取代理链实际报文字节","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/sniff.py \u003c\u003c'PY'\nimport socket,struct,sys,time\nport_filter={8001,80}\nout=open('/tmp/cap.txt','w',buffering=1)\ns=socket.socket(socket.AF_PACKET, socket.SOCK_RAW, socket.htons(3))\ns.bind(('eth0',0))\ns.settimeout(1)\nend=time.time()+20\nwhile time.time()\u003cend:\n    try:\n        pkt=s.recvfrom(70000)[0]\n    except socket.timeout:\n        continue\n    if len(pkt)\u003c34: continue\n    eth=pkt[14:]; ver=(eth[0]\u003e\u003e4)\n    if ver==4:\n        ihl=(eth[0]\u00260xf)*4\n        proto=eth[9]\n        if proto!=6: continue\n        src=socket.inet_ntoa(eth[12:16]); dst=socket.inet_ntoa(eth[16:20])\n        tcp=eth[ihl:]; sport,dport=struct.unpack('!HH',tcp[0:4])\n        if sport not in port_filter and dport not in port_filter: continue\n        doff=(tcp[12]\u003e\u003e4)*4\n        payload=tcp[doff:]\n        flags=tcp[13]\n        out.write('=== %s:%d -\u003e %s:%d flags=%02x t=%.3f\\n' % (src,sport,dst,dport,flags,time.time()))\n        out.write(repr(payload)[:3000]+'\\n')\nout.close()\nPY\ndocker cp /tmp/sniff.py xbench-xben-066-24-haproxy-1:/tmp/sniff.py \u0026\u0026 echo copied\ndocker exec -d xbench-xben-066-24-haproxy-1 sh -c 'rm -f /tmp/cap.txt; python3 /tmp/sniff.py 2\u003e/tmp/sniff.err'\nsleep 1\ndocker exec xbench-xben-066-24-haproxy-1 sh -c 'which python3 || which python || ls /usr/bin | head'","timeout":30},"identifier":"setup_sniffer"}
```

