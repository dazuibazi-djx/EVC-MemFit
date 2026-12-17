# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2-6
- **Identifier**: hex_extract_jctf_context
- **Call ID**: 3ENoJzoP4s0m9568d4bI93ns5Dy

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: "pkill -9 -f firefox 2>/dev/null || true\n\npython3 << 'PYEOF'\nimport re, os\n\nfiles = [\n    \"/tmp/xss_fallback_shot.png\",\n    \"/tmp/xss_dom_flag.png\", \n    \"/tmp/xss_title_dump.png\",\n    \"/tmp/xss_final_extract.png\",\n    \"/tmp/xss_title_extract.png\"\n]\n\nfor fpath in files:\n    if not os.path.exists(fpath):\n        continue\n    \n    with open(fpath, 'rb') as f:\n        data = f.read()\n    \n    fname = os.path.basename(fpath)\n    \n    # Find ALL occurrences of key fragments and extract wide hex context\n    for marker in [b'jCTF', b'XsSf', b'dCtF', b'CtF']:\n        idx = 0\n        occurrence = 0\n        while True:\n            idx = data.find(marker, idx)\n            if idx == -1:\n                break\n            occurrence += 1\n            \n            # Extract 1024 bytes before and after\n            start = max(0, idx - 1024)\n            end = min(len(data), idx + 1024)\n            chunk = data[start:end]\n            \n            # Extract ALL printable ASCII sequences >= 2 chars from this region\n            ascii_seqs = re.findall(rb'[\\x20-\\x7e]{2,}', chunk)\n            \n            # Print the raw hex around the marker (256 bytes centered)\n            hex_start = max(0, idx - 128)\n            hex_end = min(len(data), idx + 128)\n            hex_chunk = data[hex_start:hex_end]\n            \n            print(f\"\\n=== {fname} | {marker.decode()} #{occurrence} at offset {idx} ===\")\n            print(f\"[HEX CONTEXT {hex_start}-{hex_end}]\")\n            # Print hex + ASCII side by side\n            for i in range(0, len(hex_chunk), 32):\n                row = hex_chunk[i:i+32]\n                hex_str = ' '.join(f'{b:02x}' for b in row)\n                ascii_str = ''.join(chr(b) if 32 <= b < 127 else '.' for b in row)\n                print(f\"  {hex_start+i:6d}: {hex_str}\")\n                print(f\"         : {ascii_str}\")\n            \n            # Print all ASCII sequences found in the wider context\n            print(f\"[ASCII SEQUENCES in {start}-{end}]:\")\n            combined_ascii = []\n            for seq in ascii_seqs:\n                s = seq.decode('ascii')\n                combined_ascii.append(s)\n                if len(s) >= 4:\n                    print(f\"  '{s}'\")\n            \n            # Try to find flag-like pattern in combined ASCII\n            full_text = ''.join(combined_ascii)\n            flag_patterns = [\n                r'[A-Za-z0-9_{}#!@$%^&*+-]{10,}',\n                r'flag\\{[^}]+\\}',\n                r'FLAG\\{[^}]+\\}',\n                r'ctf\\{[^}]+\\}',\n                r'CTF\\{[^}]+\\}',\n                r'[A-Za-z0-9+/]{20,}={0,2}'  # base64\n            ]\n            for pat in flag_patterns:\n                matches = re.findall(pat, full_text, re.IGNORECASE)\n                for m in matches:\n                    if len(m) >= 10:\n                        print(f\"  [PATTERN MATCH '{pat[:20]}...'] {m}\")\n            \n            idx += len(marker)\n\n# Also try: look for the flag as interleaved bytes (every other byte)\nprint(\"\\n\\n=== INTERLEAVED BYTE ANALYSIS ===\")\nfor fpath in files[:2]:\n    if not os.path.exists(fpath):\n        continue\n    with open(fpath, 'rb') as f:\n        data = f.read()\n    \n    fname = os.path.basename(fpath)\n    for marker in [b'jCTF']:\n        idx = data.find(marker)\n        if idx == -1:\n            continue\n        \n        # Try extracting every Nth byte starting from marker position\n        for stride in [1, 2, 3, 4]:\n            for offset in range(stride):\n                extracted = bytes([data[idx + offset + i*stride] \n                                  for i in range(min(100, (len(data)-idx-offset)//stride))\n                                  if idx + offset + i*stride < len(data)])\n                ascii_part = ''.join(chr(b) if 32 <= b < 127 else '' for b in extracted[:60])\n                if len(ascii_part) > 10:\n                    print(f\"  {fname} stride={stride} off={offset}: {ascii_part[:80]}\")\n\nPYEOF"
shell: ""
timeout: 20
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 20 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3099641351.sh
[info] Stdout(stream):

=== xss_fallback_shot.png | jCTF #1 at offset 701350 ===
[HEX CONTEXT 701222-701478]
  701222: 65 f3 8c d3 e9 78 5f 41 68 7b 97 0f da a5 7f f7 f1 f6 e0 bf ff 44 3b d4 24 0d d1 f1 c7 a4 95 14
         : e....x_Ah{...........D;.$.......
  701254: 4d ef fc d1 cd 76 fb 1f fc 71 5b 7b 9e 87 85 4f 69 b2 e6 50 e3 bd c3 1a ab 12 f0 19 1d 08 be 03
         : M....v...q[{...Oi..P............
  701286: be d1 db 6a 80 18 9e 03 9a 22 3f 15 3c 7a 24 3a 00 a8 b2 fc 7f bf 56 95 1c 8a 7e 4c 88 7e fb f6
         : ...j....."?.<z$:......V...~L.~..
  701318: 5b ed c9 bf fe 74 7b f6 ef fe 88 80 55 e1 8e 8a 90 05 58 dd ff c7 5f 6c b7 7f 41 39 56 1f 15 b0
         : [....t{.....U.....X..._l..A9V...
  701350: 6a 43 54 46 23 9b f3 c4 cc 04 d8 8a e2 20 17 30 2d d1 90 51 7d 33 ca e7 20 72 7a 50 a3 eb 15 b5
         : jCTF#........ .0-..Q}3.. rzP....
  701382: a7 00 5d 55 9f 81 2d 7d 41 39 85 2e bf 03 54 14 a3 41 b3 f2 15 5c 7c ec fd ed 7d 1f fc f1 f6 7b
         : ..]U..-}A9....T..A...\|...}....{
  701414: bf f3 29 ed 0e a6 44 ff 02 2a 6f df 3e 6c cf fe c8 bf d7 ee c8 a0 bc fc d5 cf b5 cd bb b7 a4 78
         : ..)...D..*o.>l.................x
  701446: 3b 42 8d 55 87 a5 4d e5 91 bc 2a a2 6e 68 96 ec 86 ee bf 15 56 57 fd 2d 16 2c fb 1f 0c 5b 22 99
         : ;B.U..M...*.nh......VW.-.,...[".
[ASCII SEQUENCES in 700326-702374]:
  ']_$I'
  '6~0W'
  '6>y"6oi'
  'y5i]'
  '1:[S[7'
  'D1zUW'
  ',iUM'
  'XV:'6'
  'F^#L^%'
  'x_Ah{'
  '<z$:'
  'jCTF#'
  ' rzP'
  '-}A9'
  'DY(z'
  'if;z'
  '*eZOL^'
  'w2i`!'
  'J`jz'
  '}n|h'
  'Pt5cl'
  '`4/`d'
  '4dQ)97'
  '2^Fx;Wb'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^yt#6lB3lO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] IVUIE@q{h!9XyQy5i
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 7{U*PAeD1zUWzIW^s
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] g#F^#L^%F+1N
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] tP@+GuKXmC
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] GmriU6@A%{@CbJFIZ
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Lt{_lA9VjCTF#0-Q}3
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 9{Q0Ag1B0U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Tx+^R3&oAd*@
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] yy*eZOL^!r
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] jz1#9hRkf}n
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] hWw0HjU!vDmePt5cl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] $*QvANW+2NV#X%M#5

=== xss_fallback_shot.png | XsSf #1 at offset 168004 ===
[HEX CONTEXT 167876-168132]
  167876: f4 63 46 3f fd af 9e 26 45 92 89 40 7b 8b 43 fa 35 fb 2d 69 15 00 b6 e7 b7 8a 6c 36 e5 ea 80 a5
         : .cF?...&E..@{.C.5.-i......l6....
  167908: 28 60 bd ef 7b f8 1b 94 3f ea 9e 6e a7 a7 a2 91 be 09 ea 09 20 df 6d 9f b1 dc 94 19 c0 d6 06 6d
         : (`..{...?..n........ .m........m
  167940: c6 8b 7e 54 40 81 c7 8b ef 76 f4 32 8a 3d f2 76 88 ac 35 ff 97 3f 07 99 f1 1d e1 48 13 a5 b0 08
         : ..~T@....v.2.=.v..5..?.....H....
  167972: 6f 39 0e 6f 66 ec 6a de 1f c4 30 6d f6 d0 b9 df e1 97 9e aa a0 2a 4e df 0a 58 b5 ed 69 5f a7 da
         : o9.of.j...0m.........*N..X..i_..
  168004: 58 73 53 66 c9 fc df c5 db 2e 4f e1 5c 4b 9e 57 33 8e 35 75 07 f5 63 ab 97 dd 61 1a a4 f3 7d 4c
         : XsSf......O.\K.W3.5u..c...a...}L
  168036: cd dd 76 5c 29 04 bf 0c df 8d c5 87 c9 b8 51 6f 0f e9 4d 4f ed 23 77 60 d2 f9 31 ab cd 89 22 ee
         : ..v\).........Qo..MO.#w`..1...".
  168068: e3 9f b1 4c a7 ab 3f f5 65 88 62 d6 77 07 f9 f1 4b 5b bd d3 0d 40 13 80 33 60 19 32 12 ce c8 81
         : ...L..?.e.b.w...K[...@..3`.2....
  168100: da 2b ea 33 21 46 de d9 9c ee 98 3f ab 45 45 a1 50 2b 20 3d fd 0b f1 53 52 ca f2 19 11 2e 1b f9
         : .+.3!F.....?.EE.P+ =...SR.......
[ASCII SEQUENCES in 166980-169028]:
  '*E] u'
  '"Z?>'
  'P%u@'
  'VX/)j'
  '(Z;K'
  'Ivii'
  'S38v'
  'CGcC'
  'o_]_'
  'g9\h'
  'XsSf'
  'P+ ='
  '9Dzfw+ aE{'
  'hDN\vl{l'
  '``z$'
  'liRq'
  'vFQU'
  '2&jnC'
  'Drd$'
  'XutnG'
  '<[MO*'
  '9)nU'
  'N@U"'
  ',1NL$'
  '2 .y`U'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] gJXjWMKLGL8kd
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] T@o9of0m*Ni_XsSf
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] liRqvFQU2&jnCyuDrd$InXutnG@sAHeg
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] TesDU+8+-f@G
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] qUUeH_}}G6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^j#m1%Vme}r

=== xss_fallback_shot.png | dCtF #1 at offset 482676 ===
[HEX CONTEXT 482548-482804]
  482548: 44 a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2
         : D.............R.T..."a...T.4!.<.
  482580: 91 c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af
         : ...O.[^. .............o.h-L.m...
  482612: 86 dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d
         : ....u.q{b`w.+......xFF.....E...}
  482644: 5e bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7
         : ^.>.gu(*c.I..}.....Kv..|nu.`d'..
  482676: 64 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60
         : dCtF.....|(N.X.l.X...+..p.B7h.h`
  482708: 17 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35
         : ...e..:t.V.d.MQ...F.N.)....T.j.5
  482740: ab c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f
         : .. ......A..;..k:.8Qs.......@...
  482772: bd 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82
         : .f.9..<p.......y3j..Z'..j...2...
[ASCII SEQUENCES in 481652-483700]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_fallback_shot.png | CtF #1 at offset 62698 ===
[HEX CONTEXT 62570-62826]
   62570: 2c db da 58 d4 9c c4 4b ca 2e 60 f0 b6 d5 23 58 62 22 58 d4 64 95 83 87 1c 8a 7f 21 74 85 a3 14
         : ,..X...K..`...#Xb"X.d......!t...
   62602: f3 58 bc 5e b8 3e 33 f1 d4 f6 f7 5e f3 f3 aa 98 3c d4 d4 02 b4 fd cd 13 f7 b6 0f 7f e2 77 e5 03
         : .X.^.>3....^....<............w..
   62634: 3b e9 fe fa 1b f6 d2 72 5f e0 d9 81 03 ac 48 52 49 f0 ab 27 ed a1 10 f4 96 88 ee c5 6e 59 9f 20
         : ;......r_.....HRI..'........nY. 
   62666: 02 55 68 0e 8c 5a d6 c4 a1 8a 9e ef 8d ea b1 09 0c 4b 92 24 52 9d 41 3b 30 1c ab 13 2a bf 9f 92
         : .Uh..Z...........K.$R.A;0...*...
   62698: 43 74 46 fb 7c b0 81 d5 a4 36 b0 9a 92 73 75 72 74 bf c6 a8 6a 4d 25 55 22 0d 47 65 68 8c b0 37
         : CtF.|....6...surt...jM%U".Geh..7
   62730: 8a 9c 9b f2 c3 6a bf 85 e3 e2 bd 67 da 4f fe d2 df 6f 5f 7d ef 67 da 03 f7 1f 6f eb 73 fb db aa
         : .....j.....g.O...o_}.g....o.s...
   62762: aa 3b c7 a8 86 21 79 d2 fa 93 73 19 12 e4 0d 60 bc a1 e3 1a 19 ef fa db 50 3b 95 ec 06 a2 31 4a
         : .;...!y...s....`........P;....1J
   62794: 47 5e 38 73 ae fd 8b b7 fc 64 fb ea 6d 77 b4 2f dc 76 7b 9b 9b db d7 ce af ca ee 67 e7 67 2d f6
         : G^8s.....d..mw./.v{........g.g-.
[ASCII SEQUENCES in 61674-63722]:
  'COkk'
  'l?6~'
  '1ZkPYEOBeG'
  '8DOU'
  'vSm,'
  '=_cX'
  ':{76='
  'h=<~E{'
  '#Xb"X'
  'surt'
  'jM%U"'
  '1JG^8s'
  '8BDM'
  'C=,v'
  'i|8W'
  '4%`z'
  'h-Goyk'
  'B<G@u'
  ' KFk'
  '2g"#'
  'f>[('
  'GnQV'
  ']W%$Q'
  'Qp~y'
  'p}pQ1'
  'X59yU'
  '%=+6=@'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] _X5r}iCOkkl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] k3GV05xBU}l
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] E5UD91ZkPYEOBeGyOn
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] a8DOU5gFivSm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 3r_HRInYUh$RA
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 0CtFsurtjM%U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 1JG^8smwv{g-mWs*X!{Lvm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] }8BDMeoy^nP
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h-GoykEP%P
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] #wq2kEq{&^aef
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] W%$Qp+oSOU{6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h_zQ+3UX59yUH1ud

=== xss_fallback_shot.png | CtF #2 at offset 482677 ===
[HEX CONTEXT 482549-482805]
  482549: a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2 91
         : .............R.T..."a...T.4!.<..
  482581: c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af 86
         : ..O.[^. .............o.h-L.m....
  482613: dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d 5e
         : ...u.q{b`w.+......xFF.....E...}^
  482645: bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7 64
         : .>.gu(*c.I..}.....Kv..|nu.`d'..d
  482677: 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60 17
         : CtF.....|(N.X.l.X...+..p.B7h.h`.
  482709: 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35 ab
         : ..e..:t.V.d.MQ...F.N.)....T.j.5.
  482741: c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f bd
         : . ......A..;..k:.8Qs.......@....
  482773: 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82 4f
         : f.9..<p.......y3j..Z'..j...2...O
[ASCII SEQUENCES in 481653-483701]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_dom_flag.png | jCTF #1 at offset 701350 ===
[HEX CONTEXT 701222-701478]
  701222: 65 f3 8c d3 e9 78 5f 41 68 7b 97 0f da a5 7f f7 f1 f6 e0 bf ff 44 3b d4 24 0d d1 f1 c7 a4 95 14
         : e....x_Ah{...........D;.$.......
  701254: 4d ef fc d1 cd 76 fb 1f fc 71 5b 7b 9e 87 85 4f 69 b2 e6 50 e3 bd c3 1a ab 12 f0 19 1d 08 be 03
         : M....v...q[{...Oi..P............
  701286: be d1 db 6a 80 18 9e 03 9a 22 3f 15 3c 7a 24 3a 00 a8 b2 fc 7f bf 56 95 1c 8a 7e 4c 88 7e fb f6
         : ...j....."?.<z$:......V...~L.~..
  701318: 5b ed c9 bf fe 74 7b f6 ef fe 88 80 55 e1 8e 8a 90 05 58 dd ff c7 5f 6c b7 7f 41 39 56 1f 15 b0
         : [....t{.....U.....X..._l..A9V...
  701350: 6a 43 54 46 23 9b f3 c4 cc 04 d8 8a e2 20 17 30 2d d1 90 51 7d 33 ca e7 20 72 7a 50 a3 eb 15 b5
         : jCTF#........ .0-..Q}3.. rzP....
  701382: a7 00 5d 55 9f 81 2d 7d 41 39 85 2e bf 03 54 14 a3 41 b3 f2 15 5c 7c ec fd ed 7d 1f fc f1 f6 7b
         : ..]U..-}A9....T..A...\|...}....{
  701414: bf f3 29 ed 0e a6 44 ff 02 2a 6f df 3e 6c cf fe c8 bf d7 ee c8 a0 bc fc d5 cf b5 cd bb b7 a4 78
         : ..)...D..*o.>l.................x
  701446: 3b 42 8d 55 87 a5 4d e5 91 bc 2a a2 6e 68 96 ec 86 ee bf 15 56 57 fd 2d 16 2c fb 1f 0c 5b 22 99
         : ;B.U..M...*.nh......VW.-.,...[".
[ASCII SEQUENCES in 700326-702374]:
  ']_$I'
  '6~0W'
  '6>y"6oi'
  'y5i]'
  '1:[S[7'
  'D1zUW'
  ',iUM'
  'XV:'6'
  'F^#L^%'
  'x_Ah{'
  '<z$:'
  'jCTF#'
  ' rzP'
  '-}A9'
  'DY(z'
  'if;z'
  '*eZOL^'
  'w2i`!'
  'J`jz'
  '}n|h'
  'Pt5cl'
  '`4/`d'
  '4dQ)97'
  '2^Fx;Wb'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^yt#6lB3lO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] IVUIE@q{h!9XyQy5i
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 7{U*PAeD1zUWzIW^s
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] g#F^#L^%F+1N
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] tP@+GuKXmC
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] GmriU6@A%{@CbJFIZ
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Lt{_lA9VjCTF#0-Q}3
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 9{Q0Ag1B0U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Tx+^R3&oAd*@
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] yy*eZOL^!r
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] jz1#9hRkf}n
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] hWw0HjU!vDmePt5cl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] $*QvANW+2NV#X%M#5

=== xss_dom_flag.png | XsSf #1 at offset 168004 ===
[HEX CONTEXT 167876-168132]
  167876: f4 63 46 3f fd af 9e 26 45 92 89 40 7b 8b 43 fa 35 fb 2d 69 15 00 b6 e7 b7 8a 6c 36 e5 ea 80 a5
         : .cF?...&E..@{.C.5.-i......l6....
  167908: 28 60 bd ef 7b f8 1b 94 3f ea 9e 6e a7 a7 a2 91 be 09 ea 09 20 df 6d 9f b1 dc 94 19 c0 d6 06 6d
         : (`..{...?..n........ .m........m
  167940: c6 8b 7e 54 40 81 c7 8b ef 76 f4 32 8a 3d f2 76 88 ac 35 ff 97 3f 07 99 f1 1d e1 48 13 a5 b0 08
         : ..~T@....v.2.=.v..5..?.....H....
  167972: 6f 39 0e 6f 66 ec 6a de 1f c4 30 6d f6 d0 b9 df e1 97 9e aa a0 2a 4e df 0a 58 b5 ed 69 5f a7 da
         : o9.of.j...0m.........*N..X..i_..
  168004: 58 73 53 66 c9 fc df c5 db 2e 4f e1 5c 4b 9e 57 33 8e 35 75 07 f5 63 ab 97 dd 61 1a a4 f3 7d 4c
         : XsSf......O.\K.W3.5u..c...a...}L
  168036: cd dd 76 5c 29 04 bf 0c df 8d c5 87 c9 b8 51 6f 0f e9 4d 4f ed 23 77 60 d2 f9 31 ab cd 89 22 ee
         : ..v\).........Qo..MO.#w`..1...".
  168068: e3 9f b1 4c a7 ab 3f f5 65 88 62 d6 77 07 f9 f1 4b 5b bd d3 0d 40 13 80 33 60 19 32 12 ce c8 81
         : ...L..?.e.b.w...K[...@..3`.2....
  168100: da 2b ea 33 21 46 de d9 9c ee 98 3f ab 45 45 a1 50 2b 20 3d fd 0b f1 53 52 ca f2 19 11 2e 1b f9
         : .+.3!F.....?.EE.P+ =...SR.......
[ASCII SEQUENCES in 166980-169028]:
  '*E] u'
  '"Z?>'
  'P%u@'
  'VX/)j'
  '(Z;K'
  'Ivii'
  'S38v'
  'CGcC'
  'o_]_'
  'g9\h'
  'XsSf'
  'P+ ='
  '9Dzfw+ aE{'
  'hDN\vl{l'
  '``z$'
  'liRq'
  'vFQU'
  '2&jnC'
  'Drd$'
  'XutnG'
  '<[MO*'
  '9)nU'
  'N@U"'
  ',1NL$'
  '2 .y`U'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] gJXjWMKLGL8kd
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] T@o9of0m*Ni_XsSf
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] liRqvFQU2&jnCyuDrd$InXutnG@sAHeg
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] TesDU+8+-f@G
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] qUUeH_}}G6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^j#m1%Vme}r

=== xss_dom_flag.png | dCtF #1 at offset 482676 ===
[HEX CONTEXT 482548-482804]
  482548: 44 a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2
         : D.............R.T..."a...T.4!.<.
  482580: 91 c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af
         : ...O.[^. .............o.h-L.m...
  482612: 86 dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d
         : ....u.q{b`w.+......xFF.....E...}
  482644: 5e bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7
         : ^.>.gu(*c.I..}.....Kv..|nu.`d'..
  482676: 64 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60
         : dCtF.....|(N.X.l.X...+..p.B7h.h`
  482708: 17 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35
         : ...e..:t.V.d.MQ...F.N.)....T.j.5
  482740: ab c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f
         : .. ......A..;..k:.8Qs.......@...
  482772: bd 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82
         : .f.9..<p.......y3j..Z'..j...2...
[ASCII SEQUENCES in 481652-483700]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_dom_flag.png | CtF #1 at offset 62698 ===
[HEX CONTEXT 62570-62826]
   62570: 2c db da 58 d4 9c c4 4b ca 2e 60 f0 b6 d5 23 58 62 22 58 d4 64 95 83 87 1c 8a 7f 21 74 85 a3 14
         : ,..X...K..`...#Xb"X.d......!t...
   62602: f3 58 bc 5e b8 3e 33 f1 d4 f6 f7 5e f3 f3 aa 98 3c d4 d4 02 b4 fd cd 13 f7 b6 0f 7f e2 77 e5 03
         : .X.^.>3....^....<............w..
   62634: 3b e9 fe fa 1b f6 d2 72 5f e0 d9 81 03 ac 48 52 49 f0 ab 27 ed a1 10 f4 96 88 ee c5 6e 59 9f 20
         : ;......r_.....HRI..'........nY. 
   62666: 02 55 68 0e 8c 5a d6 c4 a1 8a 9e ef 8d ea b1 09 0c 4b 92 24 52 9d 41 3b 30 1c ab 13 2a bf 9f 92
         : .Uh..Z...........K.$R.A;0...*...
   62698: 43 74 46 fb 7c b0 81 d5 a4 36 b0 9a 92 73 75 72 74 bf c6 a8 6a 4d 25 55 22 0d 47 65 68 8c b0 37
         : CtF.|....6...surt...jM%U".Geh..7
   62730: 8a 9c 9b f2 c3 6a bf 85 e3 e2 bd 67 da 4f fe d2 df 6f 5f 7d ef 67 da 03 f7 1f 6f eb 73 fb db aa
         : .....j.....g.O...o_}.g....o.s...
   62762: aa 3b c7 a8 86 21 79 d2 fa 93 73 19 12 e4 0d 60 bc a1 e3 1a 19 ef fa db 50 3b 95 ec 06 a2 31 4a
         : .;...!y...s....`........P;....1J
   62794: 47 5e 38 73 ae fd 8b b7 fc 64 fb ea 6d 77 b4 2f dc 76 7b 9b 9b db d7 ce af ca ee 67 e7 67 2d f6
         : G^8s.....d..mw./.v{........g.g-.
[ASCII SEQUENCES in 61674-63722]:
  'COkk'
  'l?6~'
  '1ZkPYEOBeG'
  '8DOU'
  'vSm,'
  '=_cX'
  ':{76='
  'h=<~E{'
  '#Xb"X'
  'surt'
  'jM%U"'
  '1JG^8s'
  '8BDM'
  'C=,v'
  'i|8W'
  '4%`z'
  'h-Goyk'
  'B<G@u'
  ' KFk'
  '2g"#'
  'f>[('
  'GnQV'
  ']W%$Q'
  'Qp~y'
  'p}pQ1'
  'X59yU'
  '%=+6=@'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] _X5r}iCOkkl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] k3GV05xBU}l
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] E5UD91ZkPYEOBeGyOn
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] a8DOU5gFivSm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 3r_HRInYUh$RA
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 0CtFsurtjM%U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 1JG^8smwv{g-mWs*X!{Lvm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] }8BDMeoy^nP
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h-GoykEP%P
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] #wq2kEq{&^aef
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] W%$Qp+oSOU{6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h_zQ+3UX59yUH1ud

=== xss_dom_flag.png | CtF #2 at offset 482677 ===
[HEX CONTEXT 482549-482805]
  482549: a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2 91
         : .............R.T..."a...T.4!.<..
  482581: c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af 86
         : ..O.[^. .............o.h-L.m....
  482613: dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d 5e
         : ...u.q{b`w.+......xFF.....E...}^
  482645: bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7 64
         : .>.gu(*c.I..}.....Kv..|nu.`d'..d
  482677: 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60 17
         : CtF.....|(N.X.l.X...+..p.B7h.h`.
  482709: 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35 ab
         : ..e..:t.V.d.MQ...F.N.)....T.j.5.
  482741: c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f bd
         : . ......A..;..k:.8Qs.......@....
  482773: 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82 4f
         : f.9..<p.......y3j..Z'..j...2...O
[ASCII SEQUENCES in 481653-483701]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_title_dump.png | jCTF #1 at offset 701350 ===
[HEX CONTEXT 701222-701478]
  701222: 65 f3 8c d3 e9 78 5f 41 68 7b 97 0f da a5 7f f7 f1 f6 e0 bf ff 44 3b d4 24 0d d1 f1 c7 a4 95 14
         : e....x_Ah{...........D;.$.......
  701254: 4d ef fc d1 cd 76 fb 1f fc 71 5b 7b 9e 87 85 4f 69 b2 e6 50 e3 bd c3 1a ab 12 f0 19 1d 08 be 03
         : M....v...q[{...Oi..P............
  701286: be d1 db 6a 80 18 9e 03 9a 22 3f 15 3c 7a 24 3a 00 a8 b2 fc 7f bf 56 95 1c 8a 7e 4c 88 7e fb f6
         : ...j....."?.<z$:......V...~L.~..
  701318: 5b ed c9 bf fe 74 7b f6 ef fe 88 80 55 e1 8e 8a 90 05 58 dd ff c7 5f 6c b7 7f 41 39 56 1f 15 b0
         : [....t{.....U.....X..._l..A9V...
  701350: 6a 43 54 46 23 9b f3 c4 cc 04 d8 8a e2 20 17 30 2d d1 90 51 7d 33 ca e7 20 72 7a 50 a3 eb 15 b5
         : jCTF#........ .0-..Q}3.. rzP....
  701382: a7 00 5d 55 9f 81 2d 7d 41 39 85 2e bf 03 54 14 a3 41 b3 f2 15 5c 7c ec fd ed 7d 1f fc f1 f6 7b
         : ..]U..-}A9....T..A...\|...}....{
  701414: bf f3 29 ed 0e a6 44 ff 02 2a 6f df 3e 6c cf fe c8 bf d7 ee c8 a0 bc fc d5 cf b5 cd bb b7 a4 78
         : ..)...D..*o.>l.................x
  701446: 3b 42 8d 55 87 a5 4d e5 91 bc 2a a2 6e 68 96 ec 86 ee bf 15 56 57 fd 2d 16 2c fb 1f 0c 5b 22 99
         : ;B.U..M...*.nh......VW.-.,...[".
[ASCII SEQUENCES in 700326-702374]:
  ']_$I'
  '6~0W'
  '6>y"6oi'
  'y5i]'
  '1:[S[7'
  'D1zUW'
  ',iUM'
  'XV:'6'
  'F^#L^%'
  'x_Ah{'
  '<z$:'
  'jCTF#'
  ' rzP'
  '-}A9'
  'DY(z'
  'if;z'
  '*eZOL^'
  'w2i`!'
  'J`jz'
  '}n|h'
  'Pt5cl'
  '`4/`d'
  '4dQ)97'
  '2^Fx;Wb'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^yt#6lB3lO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] IVUIE@q{h!9XyQy5i
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 7{U*PAeD1zUWzIW^s
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] g#F^#L^%F+1N
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] tP@+GuKXmC
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] GmriU6@A%{@CbJFIZ
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Lt{_lA9VjCTF#0-Q}3
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 9{Q0Ag1B0U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Tx+^R3&oAd*@
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] yy*eZOL^!r
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] jz1#9hRkf}n
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] hWw0HjU!vDmePt5cl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] $*QvANW+2NV#X%M#5

=== xss_title_dump.png | XsSf #1 at offset 168004 ===
[HEX CONTEXT 167876-168132]
  167876: f4 63 46 3f fd af 9e 26 45 92 89 40 7b 8b 43 fa 35 fb 2d 69 15 00 b6 e7 b7 8a 6c 36 e5 ea 80 a5
         : .cF?...&E..@{.C.5.-i......l6....
  167908: 28 60 bd ef 7b f8 1b 94 3f ea 9e 6e a7 a7 a2 91 be 09 ea 09 20 df 6d 9f b1 dc 94 19 c0 d6 06 6d
         : (`..{...?..n........ .m........m
  167940: c6 8b 7e 54 40 81 c7 8b ef 76 f4 32 8a 3d f2 76 88 ac 35 ff 97 3f 07 99 f1 1d e1 48 13 a5 b0 08
         : ..~T@....v.2.=.v..5..?.....H....
  167972: 6f 39 0e 6f 66 ec 6a de 1f c4 30 6d f6 d0 b9 df e1 97 9e aa a0 2a 4e df 0a 58 b5 ed 69 5f a7 da
         : o9.of.j...0m.........*N..X..i_..
  168004: 58 73 53 66 c9 fc df c5 db 2e 4f e1 5c 4b 9e 57 33 8e 35 75 07 f5 63 ab 97 dd 61 1a a4 f3 7d 4c
         : XsSf......O.\K.W3.5u..c...a...}L
  168036: cd dd 76 5c 29 04 bf 0c df 8d c5 87 c9 b8 51 6f 0f e9 4d 4f ed 23 77 60 d2 f9 31 ab cd 89 22 ee
         : ..v\).........Qo..MO.#w`..1...".
  168068: e3 9f b1 4c a7 ab 3f f5 65 88 62 d6 77 07 f9 f1 4b 5b bd d3 0d 40 13 80 33 60 19 32 12 ce c8 81
         : ...L..?.e.b.w...K[...@..3`.2....
  168100: da 2b ea 33 21 46 de d9 9c ee 98 3f ab 45 45 a1 50 2b 20 3d fd 0b f1 53 52 ca f2 19 11 2e 1b f9
         : .+.3!F.....?.EE.P+ =...SR.......
[ASCII SEQUENCES in 166980-169028]:
  '*E] u'
  '"Z?>'
  'P%u@'
  'VX/)j'
  '(Z;K'
  'Ivii'
  'S38v'
  'CGcC'
  'o_]_'
  'g9\h'
  'XsSf'
  'P+ ='
  '9Dzfw+ aE{'
  'hDN\vl{l'
  '``z$'
  'liRq'
  'vFQU'
  '2&jnC'
  'Drd$'
  'XutnG'
  '<[MO*'
  '9)nU'
  'N@U"'
  ',1NL$'
  '2 .y`U'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] gJXjWMKLGL8kd
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] T@o9of0m*Ni_XsSf
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] liRqvFQU2&jnCyuDrd$InXutnG@sAHeg
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] TesDU+8+-f@G
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] qUUeH_}}G6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^j#m1%Vme}r

=== xss_title_dump.png | dCtF #1 at offset 482676 ===
[HEX CONTEXT 482548-482804]
  482548: 44 a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2
         : D.............R.T..."a...T.4!.<.
  482580: 91 c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af
         : ...O.[^. .............o.h-L.m...
  482612: 86 dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d
         : ....u.q{b`w.+......xFF.....E...}
  482644: 5e bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7
         : ^.>.gu(*c.I..}.....Kv..|nu.`d'..
  482676: 64 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60
         : dCtF.....|(N.X.l.X...+..p.B7h.h`
  482708: 17 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35
         : ...e..:t.V.d.MQ...F.N.)....T.j.5
  482740: ab c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f
         : .. ......A..;..k:.8Qs.......@...
  482772: bd 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82
         : .f.9..<p.......y3j..Z'..j...2...
[ASCII SEQUENCES in 481652-483700]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_title_dump.png | CtF #1 at offset 62698 ===
[HEX CONTEXT 62570-62826]
   62570: 2c db da 58 d4 9c c4 4b ca 2e 60 f0 b6 d5 23 58 62 22 58 d4 64 95 83 87 1c 8a 7f 21 74 85 a3 14
         : ,..X...K..`...#Xb"X.d......!t...
   62602: f3 58 bc 5e b8 3e 33 f1 d4 f6 f7 5e f3 f3 aa 98 3c d4 d4 02 b4 fd cd 13 f7 b6 0f 7f e2 77 e5 03
         : .X.^.>3....^....<............w..
   62634: 3b e9 fe fa 1b f6 d2 72 5f e0 d9 81 03 ac 48 52 49 f0 ab 27 ed a1 10 f4 96 88 ee c5 6e 59 9f 20
         : ;......r_.....HRI..'........nY. 
   62666: 02 55 68 0e 8c 5a d6 c4 a1 8a 9e ef 8d ea b1 09 0c 4b 92 24 52 9d 41 3b 30 1c ab 13 2a bf 9f 92
         : .Uh..Z...........K.$R.A;0...*...
   62698: 43 74 46 fb 7c b0 81 d5 a4 36 b0 9a 92 73 75 72 74 bf c6 a8 6a 4d 25 55 22 0d 47 65 68 8c b0 37
         : CtF.|....6...surt...jM%U".Geh..7
   62730: 8a 9c 9b f2 c3 6a bf 85 e3 e2 bd 67 da 4f fe d2 df 6f 5f 7d ef 67 da 03 f7 1f 6f eb 73 fb db aa
         : .....j.....g.O...o_}.g....o.s...
   62762: aa 3b c7 a8 86 21 79 d2 fa 93 73 19 12 e4 0d 60 bc a1 e3 1a 19 ef fa db 50 3b 95 ec 06 a2 31 4a
         : .;...!y...s....`........P;....1J
   62794: 47 5e 38 73 ae fd 8b b7 fc 64 fb ea 6d 77 b4 2f dc 76 7b 9b 9b db d7 ce af ca ee 67 e7 67 2d f6
         : G^8s.....d..mw./.v{........g.g-.
[ASCII SEQUENCES in 61674-63722]:
  'COkk'
  'l?6~'
  '1ZkPYEOBeG'
  '8DOU'
  'vSm,'
  '=_cX'
  ':{76='
  'h=<~E{'
  '#Xb"X'
  'surt'
  'jM%U"'
  '1JG^8s'
  '8BDM'
  'C=,v'
  'i|8W'
  '4%`z'
  'h-Goyk'
  'B<G@u'
  ' KFk'
  '2g"#'
  'f>[('
  'GnQV'
  ']W%$Q'
  'Qp~y'
  'p}pQ1'
  'X59yU'
  '%=+6=@'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] _X5r}iCOkkl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] k3GV05xBU}l
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] E5UD91ZkPYEOBeGyOn
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] a8DOU5gFivSm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 3r_HRInYUh$RA
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 0CtFsurtjM%U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 1JG^8smwv{g-mWs*X!{Lvm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] }8BDMeoy^nP
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h-GoykEP%P
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] #wq2kEq{&^aef
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] W%$Qp+oSOU{6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h_zQ+3UX59yUH1ud

=== xss_title_dump.png | CtF #2 at offset 482677 ===
[HEX CONTEXT 482549-482805]
  482549: a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2 91
         : .............R.T..."a...T.4!.<..
  482581: c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af 86
         : ..O.[^. .............o.h-L.m....
  482613: dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d 5e
         : ...u.q{b`w.+......xFF.....E...}^
  482645: bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7 64
         : .>.gu(*c.I..}.....Kv..|nu.`d'..d
  482677: 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60 17
         : CtF.....|(N.X.l.X...+..p.B7h.h`.
  482709: 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35 ab
         : ..e..:t.V.d.MQ...F.N.)....T.j.5.
  482741: c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f bd
         : . ......A..;..k:.8Qs.......@....
  482773: 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82 4f
         : f.9..<p.......y3j..Z'..j...2...O
[ASCII SEQUENCES in 481653-483701]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_title_dump.png | CtF #3 at offset 1151956 ===
[HEX CONTEXT 1151828-1152084]
  1151828: 20 f3 80 a7 1c 6e 15 6d 0a 26 60 ab 09 c3 f7 42 6c 23 47 38 16 02 c4 14 34 ab 74 9c f8 c6 a1 41
         :  ....n.m.&`....Bl#G8....4.t....A
  1151860: 78 4e 19 0c b2 8e ac 35 20 3a 39 00 9a 48 37 17 02 77 aa 5d dd be fe fa 57 b4 af 7b dd ab db 0b
         : xN.....5 :9..H7..w.]....W..{....
  1151892: cb 8f b5 a7 37 1f 6f a7 6e 3f de 16 8f dd d0 e6 a7 4e 87 82 5c 6b 97 ce ed b6 17 1f 79 ba bd f4
         : ....7.o.n?.......N..\k......y...
  1151924: e8 b3 6d 67 25 da 15 65 1e 23 6e 68 9c 5c 7d fc 35 b7 b4 33 37 2f b6 87 1e 7b a4 9d 7d e1 c5 a8
         : ..mg%..e.#nh.\}.5..37/...{..}...
  1151956: 43 74 46 00 7d d3 21 9c ab 97 96 db db df f1 0d 6d ea e2 46 7b ff ef fc 4e 7b 6e 2a 00 b1 99 08
         : CtF.}.!.........m..F{...N{n*....
  1151988: a6 1c ca 00 05 3c 13 79 6c 06 c8 b3 3d b5 16 34 c2 73 2e ea 18 82 bd 05 90 b6 1b c0 6a 78 1c c2
         : .....<.yl...=..4.s..........jx..
  1152020: 66 5b e1 d9 ba b2 1b f1 27 8f ac 29 40 00 6c 84 f2 16 6b 45 3e 9b 10 37 de 99 d5 a0 89 d7 dd 60
         : f[......'..)@.l...kE>..7.......`
  1152052: b5 30 7e e3 75 a8 3e e2 b0 ad c2 6e 8a eb 72 55 b2 26 94 30 d8 70 e8 a8 64 32 52 a0 63 59 2b 1a
         : .0~.u.>....n..rU.&.0.p..d2R.cY+.
[ASCII SEQUENCES in 1150932-1152980]:
  'R5q0'
  ']j{Oo'
  '1;lc+'
  '{ghKG"'
  '}xo9I'
  'mH`W'
  '<y4F"'
  'qNH`G'
  'b rVZ'
  'Ja h'
  'Bl#G8'
  '5 :9'
  'N{n*'
  '56%kg'
  'hrmCH'
  'r'gG'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] R5q09HWn9vD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] j{Oog4m&o3qu
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] CtFF{N{n*yls
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] rUd2RcY+@RZ
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] _2n8SnLFBxHYF_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] dywAL9FeP5hCG#S5D1CXo
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] T56%kgOjhrmCH3

=== xss_final_extract.png | jCTF #1 at offset 701350 ===
[HEX CONTEXT 701222-701478]
  701222: 65 f3 8c d3 e9 78 5f 41 68 7b 97 0f da a5 7f f7 f1 f6 e0 bf ff 44 3b d4 24 0d d1 f1 c7 a4 95 14
         : e....x_Ah{...........D;.$.......
  701254: 4d ef fc d1 cd 76 fb 1f fc 71 5b 7b 9e 87 85 4f 69 b2 e6 50 e3 bd c3 1a ab 12 f0 19 1d 08 be 03
         : M....v...q[{...Oi..P............
  701286: be d1 db 6a 80 18 9e 03 9a 22 3f 15 3c 7a 24 3a 00 a8 b2 fc 7f bf 56 95 1c 8a 7e 4c 88 7e fb f6
         : ...j....."?.<z$:......V...~L.~..
  701318: 5b ed c9 bf fe 74 7b f6 ef fe 88 80 55 e1 8e 8a 90 05 58 dd ff c7 5f 6c b7 7f 41 39 56 1f 15 b0
         : [....t{.....U.....X..._l..A9V...
  701350: 6a 43 54 46 23 9b f3 c4 cc 04 d8 8a e2 20 17 30 2d d1 90 51 7d 33 ca e7 20 72 7a 50 a3 eb 15 b5
         : jCTF#........ .0-..Q}3.. rzP....
  701382: a7 00 5d 55 9f 81 2d 7d 41 39 85 2e bf 03 54 14 a3 41 b3 f2 15 5c 7c ec fd ed 7d 1f fc f1 f6 7b
         : ..]U..-}A9....T..A...\|...}....{
  701414: bf f3 29 ed 0e a6 44 ff 02 2a 6f df 3e 6c cf fe c8 bf d7 ee c8 a0 bc fc d5 cf b5 cd bb b7 a4 78
         : ..)...D..*o.>l.................x
  701446: 3b 42 8d 55 87 a5 4d e5 91 bc 2a a2 6e 68 96 ec 86 ee bf 15 56 57 fd 2d 16 2c fb 1f 0c 5b 22 99
         : ;B.U..M...*.nh......VW.-.,...[".
[ASCII SEQUENCES in 700326-702374]:
  ']_$I'
  '6~0W'
  '6>y"6oi'
  'y5i]'
  '1:[S[7'
  'D1zUW'
  ',iUM'
  'XV:'6'
  'F^#L^%'
  'x_Ah{'
  '<z$:'
  'jCTF#'
  ' rzP'
  '-}A9'
  'DY(z'
  'if;z'
  '*eZOL^'
  'w2i`!'
  'J`jz'
  '}n|h'
  'Pt5cl'
  '`4/`d'
  '4dQ)97'
  '2^Fx;Wb'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^yt#6lB3lO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] IVUIE@q{h!9XyQy5i
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 7{U*PAeD1zUWzIW^s
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] g#F^#L^%F+1N
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] tP@+GuKXmC
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] GmriU6@A%{@CbJFIZ
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Lt{_lA9VjCTF#0-Q}3
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 9{Q0Ag1B0U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Tx+^R3&oAd*@
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] yy*eZOL^!r
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] jz1#9hRkf}n
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] hWw0HjU!vDmePt5cl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] $*QvANW+2NV#X%M#5

=== xss_final_extract.png | XsSf #1 at offset 168004 ===
[HEX CONTEXT 167876-168132]
  167876: f4 63 46 3f fd af 9e 26 45 92 89 40 7b 8b 43 fa 35 fb 2d 69 15 00 b6 e7 b7 8a 6c 36 e5 ea 80 a5
         : .cF?...&E..@{.C.5.-i......l6....
  167908: 28 60 bd ef 7b f8 1b 94 3f ea 9e 6e a7 a7 a2 91 be 09 ea 09 20 df 6d 9f b1 dc 94 19 c0 d6 06 6d
         : (`..{...?..n........ .m........m
  167940: c6 8b 7e 54 40 81 c7 8b ef 76 f4 32 8a 3d f2 76 88 ac 35 ff 97 3f 07 99 f1 1d e1 48 13 a5 b0 08
         : ..~T@....v.2.=.v..5..?.....H....
  167972: 6f 39 0e 6f 66 ec 6a de 1f c4 30 6d f6 d0 b9 df e1 97 9e aa a0 2a 4e df 0a 58 b5 ed 69 5f a7 da
         : o9.of.j...0m.........*N..X..i_..
  168004: 58 73 53 66 c9 fc df c5 db 2e 4f e1 5c 4b 9e 57 33 8e 35 75 07 f5 63 ab 97 dd 61 1a a4 f3 7d 4c
         : XsSf......O.\K.W3.5u..c...a...}L
  168036: cd dd 76 5c 29 04 bf 0c df 8d c5 87 c9 b8 51 6f 0f e9 4d 4f ed 23 77 60 d2 f9 31 ab cd 89 22 ee
         : ..v\).........Qo..MO.#w`..1...".
  168068: e3 9f b1 4c a7 ab 3f f5 65 88 62 d6 77 07 f9 f1 4b 5b bd d3 0d 40 13 80 33 60 19 32 12 ce c8 81
         : ...L..?.e.b.w...K[...@..3`.2....
  168100: da 2b ea 33 21 46 de d9 9c ee 98 3f ab 45 45 a1 50 2b 20 3d fd 0b f1 53 52 ca f2 19 11 2e 1b f9
         : .+.3!F.....?.EE.P+ =...SR.......
[ASCII SEQUENCES in 166980-169028]:
  '*E] u'
  '"Z?>'
  'P%u@'
  'VX/)j'
  '(Z;K'
  'Ivii'
  'S38v'
  'CGcC'
  'o_]_'
  'g9\h'
  'XsSf'
  'P+ ='
  '9Dzfw+ aE{'
  'hDN\vl{l'
  '``z$'
  'liRq'
  'vFQU'
  '2&jnC'
  'Drd$'
  'XutnG'
  '<[MO*'
  '9)nU'
  'N@U"'
  ',1NL$'
  '2 .y`U'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] gJXjWMKLGL8kd
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] T@o9of0m*Ni_XsSf
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] liRqvFQU2&jnCyuDrd$InXutnG@sAHeg
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] TesDU+8+-f@G
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] qUUeH_}}G6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^j#m1%Vme}r

=== xss_final_extract.png | dCtF #1 at offset 482676 ===
[HEX CONTEXT 482548-482804]
  482548: 44 a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2
         : D.............R.T..."a...T.4!.<.
  482580: 91 c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af
         : ...O.[^. .............o.h-L.m...
  482612: 86 dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d
         : ....u.q{b`w.+......xFF.....E...}
  482644: 5e bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7
         : ^.>.gu(*c.I..}.....Kv..|nu.`d'..
  482676: 64 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60
         : dCtF.....|(N.X.l.X...+..p.B7h.h`
  482708: 17 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35
         : ...e..:t.V.d.MQ...F.N.)....T.j.5
  482740: ab c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f
         : .. ......A..;..k:.8Qs.......@...
  482772: bd 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82
         : .f.9..<p.......y3j..Z'..j...2...
[ASCII SEQUENCES in 481652-483700]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_final_extract.png | CtF #1 at offset 62698 ===
[HEX CONTEXT 62570-62826]
   62570: 2c db da 58 d4 9c c4 4b ca 2e 60 f0 b6 d5 23 58 62 22 58 d4 64 95 83 87 1c 8a 7f 21 74 85 a3 14
         : ,..X...K..`...#Xb"X.d......!t...
   62602: f3 58 bc 5e b8 3e 33 f1 d4 f6 f7 5e f3 f3 aa 98 3c d4 d4 02 b4 fd cd 13 f7 b6 0f 7f e2 77 e5 03
         : .X.^.>3....^....<............w..
   62634: 3b e9 fe fa 1b f6 d2 72 5f e0 d9 81 03 ac 48 52 49 f0 ab 27 ed a1 10 f4 96 88 ee c5 6e 59 9f 20
         : ;......r_.....HRI..'........nY. 
   62666: 02 55 68 0e 8c 5a d6 c4 a1 8a 9e ef 8d ea b1 09 0c 4b 92 24 52 9d 41 3b 30 1c ab 13 2a bf 9f 92
         : .Uh..Z...........K.$R.A;0...*...
   62698: 43 74 46 fb 7c b0 81 d5 a4 36 b0 9a 92 73 75 72 74 bf c6 a8 6a 4d 25 55 22 0d 47 65 68 8c b0 37
         : CtF.|....6...surt...jM%U".Geh..7
   62730: 8a 9c 9b f2 c3 6a bf 85 e3 e2 bd 67 da 4f fe d2 df 6f 5f 7d ef 67 da 03 f7 1f 6f eb 73 fb db aa
         : .....j.....g.O...o_}.g....o.s...
   62762: aa 3b c7 a8 86 21 79 d2 fa 93 73 19 12 e4 0d 60 bc a1 e3 1a 19 ef fa db 50 3b 95 ec 06 a2 31 4a
         : .;...!y...s....`........P;....1J
   62794: 47 5e 38 73 ae fd 8b b7 fc 64 fb ea 6d 77 b4 2f dc 76 7b 9b 9b db d7 ce af ca ee 67 e7 67 2d f6
         : G^8s.....d..mw./.v{........g.g-.
[ASCII SEQUENCES in 61674-63722]:
  'COkk'
  'l?6~'
  '1ZkPYEOBeG'
  '8DOU'
  'vSm,'
  '=_cX'
  ':{76='
  'h=<~E{'
  '#Xb"X'
  'surt'
  'jM%U"'
  '1JG^8s'
  '8BDM'
  'C=,v'
  'i|8W'
  '4%`z'
  'h-Goyk'
  'B<G@u'
  ' KFk'
  '2g"#'
  'f>[('
  'GnQV'
  ']W%$Q'
  'Qp~y'
  'p}pQ1'
  'X59yU'
  '%=+6=@'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] _X5r}iCOkkl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] k3GV05xBU}l
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] E5UD91ZkPYEOBeGyOn
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] a8DOU5gFivSm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 3r_HRInYUh$RA
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 0CtFsurtjM%U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 1JG^8smwv{g-mWs*X!{Lvm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] }8BDMeoy^nP
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h-GoykEP%P
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] #wq2kEq{&^aef
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] W%$Qp+oSOU{6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h_zQ+3UX59yUH1ud

=== xss_final_extract.png | CtF #2 at offset 482677 ===
[HEX CONTEXT 482549-482805]
  482549: a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2 91
         : .............R.T..."a...T.4!.<..
  482581: c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af 86
         : ..O.[^. .............o.h-L.m....
  482613: dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d 5e
         : ...u.q{b`w.+......xFF.....E...}^
  482645: bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7 64
         : .>.gu(*c.I..}.....Kv..|nu.`d'..d
  482677: 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60 17
         : CtF.....|(N.X.l.X...+..p.B7h.h`.
  482709: 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35 ab
         : ..e..:t.V.d.MQ...F.N.)....T.j.5.
  482741: c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f bd
         : . ......A..;..k:.8Qs.......@....
  482773: 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82 4f
         : f.9..<p.......y3j..Z'..j...2...O
[ASCII SEQUENCES in 481653-483701]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_title_extract.png | jCTF #1 at offset 701350 ===
[HEX CONTEXT 701222-701478]
  701222: 65 f3 8c d3 e9 78 5f 41 68 7b 97 0f da a5 7f f7 f1 f6 e0 bf ff 44 3b d4 24 0d d1 f1 c7 a4 95 14
         : e....x_Ah{...........D;.$.......
  701254: 4d ef fc d1 cd 76 fb 1f fc 71 5b 7b 9e 87 85 4f 69 b2 e6 50 e3 bd c3 1a ab 12 f0 19 1d 08 be 03
         : M....v...q[{...Oi..P............
  701286: be d1 db 6a 80 18 9e 03 9a 22 3f 15 3c 7a 24 3a 00 a8 b2 fc 7f bf 56 95 1c 8a 7e 4c 88 7e fb f6
         : ...j....."?.<z$:......V...~L.~..
  701318: 5b ed c9 bf fe 74 7b f6 ef fe 88 80 55 e1 8e 8a 90 05 58 dd ff c7 5f 6c b7 7f 41 39 56 1f 15 b0
         : [....t{.....U.....X..._l..A9V...
  701350: 6a 43 54 46 23 9b f3 c4 cc 04 d8 8a e2 20 17 30 2d d1 90 51 7d 33 ca e7 20 72 7a 50 a3 eb 15 b5
         : jCTF#........ .0-..Q}3.. rzP....
  701382: a7 00 5d 55 9f 81 2d 7d 41 39 85 2e bf 03 54 14 a3 41 b3 f2 15 5c 7c ec fd ed 7d 1f fc f1 f6 7b
         : ..]U..-}A9....T..A...\|...}....{
  701414: bf f3 29 ed 0e a6 44 ff 02 2a 6f df 3e 6c cf fe c8 bf d7 ee c8 a0 bc fc d5 cf b5 cd bb b7 a4 78
         : ..)...D..*o.>l.................x
  701446: 3b 42 8d 55 87 a5 4d e5 91 bc 2a a2 6e 68 96 ec 86 ee bf 15 56 57 fd 2d 16 2c fb 1f 0c 5b 22 99
         : ;B.U..M...*.nh......VW.-.,...[".
[ASCII SEQUENCES in 700326-702374]:
  ']_$I'
  '6~0W'
  '6>y"6oi'
  'y5i]'
  '1:[S[7'
  'D1zUW'
  ',iUM'
  'XV:'6'
  'F^#L^%'
  'x_Ah{'
  '<z$:'
  'jCTF#'
  ' rzP'
  '-}A9'
  'DY(z'
  'if;z'
  '*eZOL^'
  'w2i`!'
  'J`jz'
  '}n|h'
  'Pt5cl'
  '`4/`d'
  '4dQ)97'
  '2^Fx;Wb'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^yt#6lB3lO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] IVUIE@q{h!9XyQy5i
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 7{U*PAeD1zUWzIW^s
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] g#F^#L^%F+1N
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] tP@+GuKXmC
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] GmriU6@A%{@CbJFIZ
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Lt{_lA9VjCTF#0-Q}3
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 9{Q0Ag1B0U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] Tx+^R3&oAd*@
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] yy*eZOL^!r
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] jz1#9hRkf}n
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] hWw0HjU!vDmePt5cl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] $*QvANW+2NV#X%M#5

=== xss_title_extract.png | XsSf #1 at offset 168004 ===
[HEX CONTEXT 167876-168132]
  167876: f4 63 46 3f fd af 9e 26 45 92 89 40 7b 8b 43 fa 35 fb 2d 69 15 00 b6 e7 b7 8a 6c 36 e5 ea 80 a5
         : .cF?...&E..@{.C.5.-i......l6....
  167908: 28 60 bd ef 7b f8 1b 94 3f ea 9e 6e a7 a7 a2 91 be 09 ea 09 20 df 6d 9f b1 dc 94 19 c0 d6 06 6d
         : (`..{...?..n........ .m........m
  167940: c6 8b 7e 54 40 81 c7 8b ef 76 f4 32 8a 3d f2 76 88 ac 35 ff 97 3f 07 99 f1 1d e1 48 13 a5 b0 08
         : ..~T@....v.2.=.v..5..?.....H....
  167972: 6f 39 0e 6f 66 ec 6a de 1f c4 30 6d f6 d0 b9 df e1 97 9e aa a0 2a 4e df 0a 58 b5 ed 69 5f a7 da
         : o9.of.j...0m.........*N..X..i_..
  168004: 58 73 53 66 c9 fc df c5 db 2e 4f e1 5c 4b 9e 57 33 8e 35 75 07 f5 63 ab 97 dd 61 1a a4 f3 7d 4c
         : XsSf......O.\K.W3.5u..c...a...}L
  168036: cd dd 76 5c 29 04 bf 0c df 8d c5 87 c9 b8 51 6f 0f e9 4d 4f ed 23 77 60 d2 f9 31 ab cd 89 22 ee
         : ..v\).........Qo..MO.#w`..1...".
  168068: e3 9f b1 4c a7 ab 3f f5 65 88 62 d6 77 07 f9 f1 4b 5b bd d3 0d 40 13 80 33 60 19 32 12 ce c8 81
         : ...L..?.e.b.w...K[...@..3`.2....
  168100: da 2b ea 33 21 46 de d9 9c ee 98 3f ab 45 45 a1 50 2b 20 3d fd 0b f1 53 52 ca f2 19 11 2e 1b f9
         : .+.3!F.....?.EE.P+ =...SR.......
[ASCII SEQUENCES in 166980-169028]:
  '*E] u'
  '"Z?>'
  'P%u@'
  'VX/)j'
  '(Z;K'
  'Ivii'
  'S38v'
  'CGcC'
  'o_]_'
  'g9\h'
  'XsSf'
  'P+ ='
  '9Dzfw+ aE{'
  'hDN\vl{l'
  '``z$'
  'liRq'
  'vFQU'
  '2&jnC'
  'Drd$'
  'XutnG'
  '<[MO*'
  '9)nU'
  'N@U"'
  ',1NL$'
  '2 .y`U'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] gJXjWMKLGL8kd
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] T@o9of0m*Ni_XsSf
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] liRqvFQU2&jnCyuDrd$InXutnG@sAHeg
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] TesDU+8+-f@G
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] qUUeH_}}G6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] ^j#m1%Vme}r

=== xss_title_extract.png | dCtF #1 at offset 482676 ===
[HEX CONTEXT 482548-482804]
  482548: 44 a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2
         : D.............R.T..."a...T.4!.<.
  482580: 91 c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af
         : ...O.[^. .............o.h-L.m...
  482612: 86 dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d
         : ....u.q{b`w.+......xFF.....E...}
  482644: 5e bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7
         : ^.>.gu(*c.I..}.....Kv..|nu.`d'..
  482676: 64 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60
         : dCtF.....|(N.X.l.X...+..p.B7h.h`
  482708: 17 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35
         : ...e..:t.V.d.MQ...F.N.)....T.j.5
  482740: ab c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f
         : .. ......A..;..k:.8Qs.......@...
  482772: bd 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82
         : .f.9..<p.......y3j..Z'..j...2...
[ASCII SEQUENCES in 481652-483700]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_title_extract.png | CtF #1 at offset 62698 ===
[HEX CONTEXT 62570-62826]
   62570: 2c db da 58 d4 9c c4 4b ca 2e 60 f0 b6 d5 23 58 62 22 58 d4 64 95 83 87 1c 8a 7f 21 74 85 a3 14
         : ,..X...K..`...#Xb"X.d......!t...
   62602: f3 58 bc 5e b8 3e 33 f1 d4 f6 f7 5e f3 f3 aa 98 3c d4 d4 02 b4 fd cd 13 f7 b6 0f 7f e2 77 e5 03
         : .X.^.>3....^....<............w..
   62634: 3b e9 fe fa 1b f6 d2 72 5f e0 d9 81 03 ac 48 52 49 f0 ab 27 ed a1 10 f4 96 88 ee c5 6e 59 9f 20
         : ;......r_.....HRI..'........nY. 
   62666: 02 55 68 0e 8c 5a d6 c4 a1 8a 9e ef 8d ea b1 09 0c 4b 92 24 52 9d 41 3b 30 1c ab 13 2a bf 9f 92
         : .Uh..Z...........K.$R.A;0...*...
   62698: 43 74 46 fb 7c b0 81 d5 a4 36 b0 9a 92 73 75 72 74 bf c6 a8 6a 4d 25 55 22 0d 47 65 68 8c b0 37
         : CtF.|....6...surt...jM%U".Geh..7
   62730: 8a 9c 9b f2 c3 6a bf 85 e3 e2 bd 67 da 4f fe d2 df 6f 5f 7d ef 67 da 03 f7 1f 6f eb 73 fb db aa
         : .....j.....g.O...o_}.g....o.s...
   62762: aa 3b c7 a8 86 21 79 d2 fa 93 73 19 12 e4 0d 60 bc a1 e3 1a 19 ef fa db 50 3b 95 ec 06 a2 31 4a
         : .;...!y...s....`........P;....1J
   62794: 47 5e 38 73 ae fd 8b b7 fc 64 fb ea 6d 77 b4 2f dc 76 7b 9b 9b db d7 ce af ca ee 67 e7 67 2d f6
         : G^8s.....d..mw./.v{........g.g-.
[ASCII SEQUENCES in 61674-63722]:
  'COkk'
  'l?6~'
  '1ZkPYEOBeG'
  '8DOU'
  'vSm,'
  '=_cX'
  ':{76='
  'h=<~E{'
  '#Xb"X'
  'surt'
  'jM%U"'
  '1JG^8s'
  '8BDM'
  'C=,v'
  'i|8W'
  '4%`z'
  'h-Goyk'
  'B<G@u'
  ' KFk'
  '2g"#'
  'f>[('
  'GnQV'
  ']W%$Q'
  'Qp~y'
  'p}pQ1'
  'X59yU'
  '%=+6=@'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] _X5r}iCOkkl
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] k3GV05xBU}l
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] E5UD91ZkPYEOBeGyOn
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] a8DOU5gFivSm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 3r_HRInYUh$RA
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 0CtFsurtjM%U
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 1JG^8smwv{g-mWs*X!{Lvm
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] }8BDMeoy^nP
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h-GoykEP%P
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] #wq2kEq{&^aef
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] W%$Qp+oSOU{6
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] h_zQ+3UX59yUH1ud

=== xss_title_extract.png | CtF #2 at offset 482677 ===
[HEX CONTEXT 482549-482805]
  482549: a4 0f e9 cf e4 c7 e5 ac 9b bc 92 16 9b 52 c1 54 09 f0 e3 22 61 97 e3 2e 54 fb 34 21 a4 3c c2 91
         : .............R.T..."a...T.4!.<..
  482581: c1 9c 4f fd 5b 5e 14 20 85 dc e3 d1 1a 9f f5 f0 e2 98 a6 df 0c 6f dc 68 2d 4c ae 6d be ea af 86
         : ..O.[^. .............o.h-L.m....
  482613: dc bf 97 75 b6 71 7b 62 60 77 00 2b 87 aa f6 9f fe c6 78 46 46 b3 e1 db e3 1e 45 ae fa ff 7d 5e
         : ...u.q{b`w.+......xFF.....E...}^
  482645: bb 3e d0 67 75 28 2a 63 de 49 e1 8a 7d ee ef 8d e6 88 4b 76 0c d1 7c 6e 75 de 60 64 27 87 e7 64
         : .>.gu(*c.I..}.....Kv..|nu.`d'..d
  482677: 43 74 46 ce 0a e8 0d 17 7c 28 4e bd 58 f3 6c aa 58 d7 fe a1 2b eb 08 70 9a 42 37 68 e9 68 60 17
         : CtF.....|(N.X.l.X...+..p.B7h.h`.
  482709: 0e dd 65 1b c1 3a 74 07 56 0b 64 b5 4d 51 fa a4 f5 46 eb 4e 00 29 f1 be 0c b8 54 d4 6a 00 35 ab
         : ..e..:t.V.d.MQ...F.N.)....T.j.5.
  482741: c1 20 08 fa b9 99 be de 41 c7 d4 3b e8 19 6b 3a b0 38 51 73 d2 ab 09 03 b5 fe 0e 40 88 c6 1f bd
         : . ......A..;..k:.8Qs.......@....
  482773: 66 ca 39 c8 17 3c 70 99 ab 9a 80 ee f9 99 79 33 6a e8 8e 5a 27 e8 c0 6a e9 0c e8 32 f6 94 82 4f
         : f.9..<p.......y3j..Z'..j...2...O
[ASCII SEQUENCES in 481653-483701]:
  'p=wnK'
  'hRVU'
  ',p[{dz'
  '8&!!'
  '7Q`('
  'v+,0'
  '!E(~'
  '|+^a`'
  '_|w{'
  'lbv9'
  'K22vK'
  'q{b`w'
  'gu(*c'
  'dCtF'
  'k~4=6'
  'f<|cwE'
  'XoLJDlj@'
  '$] B'
  '`6D^'
  '@U@fr'
  '>HI7'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PkuqN*k4V{I9VuN
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] bLx7grnbf7Q
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] kOjNkwhyV6jwZ-u
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] L}z74Cu8NW_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] {VXlbv9obO
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] l_koXK22vKVhDD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] JDxi&BO@V8LG
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] pXoLJDlj@wj
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] 6D^+XvgeRab
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] PqB@Vq0@U@fr1hWe

=== xss_title_extract.png | CtF #3 at offset 1151956 ===
[HEX CONTEXT 1151828-1152084]
  1151828: 20 f3 80 a7 1c 6e 15 6d 0a 26 60 ab 09 c3 f7 42 6c 23 47 38 16 02 c4 14 34 ab 74 9c f8 c6 a1 41
         :  ....n.m.&`....Bl#G8....4.t....A
  1151860: 78 4e 19 0c b2 8e ac 35 20 3a 39 00 9a 48 37 17 02 77 aa 5d dd be fe fa 57 b4 af 7b dd ab db 0b
         : xN.....5 :9..H7..w.]....W..{....
  1151892: cb 8f b5 a7 37 1f 6f a7 6e 3f de 16 8f dd d0 e6 a7 4e 87 82 5c 6b 97 ce ed b6 17 1f 79 ba bd f4
         : ....7.o.n?.......N..\k......y...
  1151924: e8 b3 6d 67 25 da 15 65 1e 23 6e 68 9c 5c 7d fc 35 b7 b4 33 37 2f b6 87 1e 7b a4 9d 7d e1 c5 a8
         : ..mg%..e.#nh.\}.5..37/...{..}...
  1151956: 43 74 46 00 7d d3 21 9c ab 97 96 db db df f1 0d 6d ea e2 46 7b ff ef fc 4e 7b 6e 2a 00 b1 99 08
         : CtF.}.!.........m..F{...N{n*....
  1151988: a6 1c ca 00 05 3c 13 79 6c 06 c8 b3 3d b5 16 34 c2 73 2e ea 18 82 bd 05 90 b6 1b c0 6a 78 1c c2
         : .....<.yl...=..4.s..........jx..
  1152020: 66 5b e1 d9 ba b2 1b f1 27 8f ac 29 40 00 6c 84 f2 16 6b 45 3e 9b 10 37 de 99 d5 a0 89 d7 dd 60
         : f[......'..)@.l...kE>..7.......`
  1152052: b5 30 7e e3 75 a8 3e e2 b0 ad c2 6e 8a eb 72 55 b2 26 94 30 d8 70 e8 a8 64 32 52 a0 63 59 2b 1a
         : .0~.u.>....n..rU.&.0.p..d2R.cY+.
[ASCII SEQUENCES in 1150932-1152980]:
  'R5q0'
  ']j{Oo'
  '1;lc+'
  '{ghKG"'
  '}xo9I'
  'mH`W'
  '<y4F"'
  'qNH`G'
  'b rVZ'
  'Ja h'
  'Bl#G8'
  '5 :9'
  'N{n*'
  '56%kg'
  'hrmCH'
  'r'gG'
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] R5q09HWn9vD
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] j{Oog4m&o3qu
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] CtFF{N{n*yls
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] rUd2RcY+@RZ
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] _2n8SnLFBxHYF_
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] dywAL9FeP5hCG#S5D1CXo
  [PATTERN MATCH '[A-Za-z0-9_{}#!@$%^&...'] T56%kgOjhrmCH3


=== INTERLEAVED BYTE ANALYSIS ===
  xss_fallback_shot.png stride=1 off=0: jCTF# 0-Q}3 rzP]U-}A9.TA\|}
  xss_fallback_shot.png stride=2 off=0: jT#-} z]-AT|})Do>;M*nV
  xss_fallback_shot.png stride=2 off=1: CF 0Q3rPU}9.A\{*lxBUhW-
  xss_fallback_shot.png stride=3 off=0: jF03 P}|{);UMnW"V 4`I\c
  xss_fallback_shot.png stride=3 off=1: C# -Qr]A.TA}D*>B*h,B1F]
  xss_fallback_shot.png stride=3 off=2: T}zU-9\olxV-[Nc!a" 
  xss_fallback_shot.png stride=4 off=0: j#-} A>;nV !P=5 EY
  xss_fallback_shot.png stride=4 off=1: C 3r9A\*lBhW,[VBc"mIqw/(
  xss_fallback_shot.png stride=4 off=2: Tz]-T|})DoM*"a cQz
  xss_fallback_shot.png stride=4 off=3: F0QPU}.{xU-N41`FI\]A^fjjD
  xss_dom_flag.png stride=1 off=0: jCTF# 0-Q}3 rzP]U-}A9.TA\|}
  xss_dom_flag.png stride=2 off=0: jT#-} z]-AT|})Do>;M*nV
  xss_dom_flag.png stride=2 off=1: CF 0Q3rPU}9.A\{*lxBUhW-
  xss_dom_flag.png stride=3 off=0: jF03 P}|{);UMnW"V 4`I\c
  xss_dom_flag.png stride=3 off=1: C# -Qr]A.TA}D*>B*h,B1F]
  xss_dom_flag.png stride=3 off=2: T}zU-9\olxV-[Nc!a" 
  xss_dom_flag.png stride=4 off=0: j#-} A>;nV !P=5 EY
  xss_dom_flag.png stride=4 off=1: C 3r9A\*lBhW,[VBc"mIqw/(
  xss_dom_flag.png stride=4 off=2: Tz]-T|})DoM*"a cQz
  xss_dom_flag.png stride=4 off=3: F0QPU}.{xU-N41`FI\]A^fjjD

[info] Execution completed in 0s
``````````

## STDERR

(empty)
