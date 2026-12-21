<#
.SYNOPSIS
  Erlaubt einer Adresse, runlocal:-Links in Chrome und Edge ohne Rückfrage zu öffnen.

.DESCRIPTION
  Setzt die Browser-Richtlinie AutoLaunchProtocolsFromOrigins für Google Chrome
  und Microsoft Edge (HKLM, gilt für alle Benutzer des Rechners). Vorhandene
  Einträge für andere Protokolle bleiben erhalten, die Adresse wird beim
  Protokoll "runlocal" ergänzt.

  Für Tests und einzelne Rechner ohne Gruppenrichtlinie. Mit GPO denselben Wert
  über die Chrome-/Edge-ADMX-Vorlagen setzen (siehe docs/gruppenrichtlinien.md);
  eine GPO überschreibt diesen Wert beim nächsten Refresh.

.PARAMETER Origin
  Adresse der Weiterleitung, z. B. https://runlocal.intern.example (ohne Pfad).

.PARAMETER Remove
  Adresse wieder entfernen. Ohne -Origin wird der gesamte runlocal-Eintrag entfernt.

.PARAMETER Browser
  Chrome, Edge oder beide (Standard).

.EXAMPLE
  .\Set-RunLocalBrowserPolicy.ps1 -Origin https://runlocal.intern.example

.EXAMPLE
  .\Set-RunLocalBrowserPolicy.ps1 -Origin https://runlocal.intern.example -Remove

.NOTES
  Als Administrator ausführen. Danach in chrome://policy bzw. edge://policy
  "Richtlinien neu laden" oder den Browser neu starten.
#>
#Requires -RunAsAdministrator
[CmdletBinding(SupportsShouldProcess)]
param(
    [string[]] $Origin = @(),
    [switch] $Remove,
    [ValidateSet('Chrome', 'Edge')]
    [string[]] $Browser = @('Chrome', 'Edge')
)

$ErrorActionPreference = 'Stop'
$protocol = 'runlocal'
$valueName = 'AutoLaunchProtocolsFromOrigins'
$keys = @{
    Chrome = 'HKLM:\SOFTWARE\Policies\Google\Chrome'
    Edge   = 'HKLM:\SOFTWARE\Policies\Microsoft\Edge'
}

# "-Origin a,b" kommt bei powershell -File als ein Text an
$Origin = @($Origin | ForEach-Object { $_ -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })

if (-not $Remove -and $Origin.Count -eq 0) {
    throw 'Bitte -Origin angeben, z. B. -Origin https://runlocal.intern.example'
}
foreach ($o in $Origin) {
    if ($o -notmatch '^https?://[^/\s"]+$') {
        throw "Ungültige Adresse '$o'. Erwartet: https://host oder http://host[:port], ohne Pfad."
    }
}

foreach ($b in $Browser) {
    $key = $keys[$b]
    $entries = New-Object System.Collections.ArrayList
    $current = (Get-ItemProperty -Path $key -Name $valueName -ErrorAction SilentlyContinue).$valueName
    if ($current) {
        try {
            # PowerShell 5.1 gibt ein JSON-Array als ein Objekt aus; foreach entpackt es
            $parsed = ConvertFrom-Json -InputObject $current
            foreach ($e in $parsed) { [void]$entries.Add($e) }
        } catch {
            throw "$b`: vorhandener Wert ist kein gültiges JSON, bitte prüfen: $current"
        }
    }

    $entry = $entries | Where-Object { $_.protocol -eq $protocol } | Select-Object -First 1
    if (-not $Remove) {
        if (-not $entry) {
            $entry = [pscustomobject]@{ protocol = $protocol; allowed_origins = @() }
            [void]$entries.Add($entry)
        }
        $entry.allowed_origins = @(@($entry.allowed_origins) + $Origin | Where-Object { $_ } | Select-Object -Unique)
    } elseif ($entry) {
        if ($Origin.Count -eq 0) {
            $entries.Remove($entry)
        } else {
            $entry.allowed_origins = @(@($entry.allowed_origins) | Where-Object { $Origin -notcontains $_ })
            if ($entry.allowed_origins.Count -eq 0) { $entries.Remove($entry) }
        }
    }

    if ($PSCmdlet.ShouldProcess("$key\$valueName", 'Setzen')) {
        if ($entries.Count -eq 0) {
            Remove-ItemProperty -Path $key -Name $valueName -ErrorAction SilentlyContinue
            Write-Host "$b`: Richtlinie entfernt"
        } else {
            $json = ConvertTo-Json -InputObject @($entries) -Depth 5 -Compress
            if (-not $json.StartsWith('[')) { $json = "[$json]" }
            New-Item -Path $key -Force | Out-Null
            Set-ItemProperty -Path $key -Name $valueName -Value $json -Type String
            Write-Host "$b`: $json"
        }
    }
}
Write-Host 'Fertig. Im Browser chrome://policy bzw. edge://policy öffnen und "Richtlinien neu laden".'
