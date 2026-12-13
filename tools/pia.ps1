<#
.SYNOPSIS
    Lance une commande en root sur les Raspberry Pi, par clé SSH (sans mot de passe).

.DESCRIPTION
    La commande est lancée EN PARALLÈLE sur les Pi de la liste $PiList
    (en haut du script), en root@<pi> avec la clé SSH, sans mot de passe.
    Chaque ligne de sortie est préfixée par le nom du Pi, puis un résumé
    OK / ÉCHEC est affiché.

    PARAMÈTRES
      "commande"   Commande à lancer en root (bash -l). Non interactive.
      -l           Liste numérotée des Pi + infos (état, version de
                   pi-appliance installée, modèle, OS, noyau, uptime, IP,
                   disque, présence de pia). Combinable avec -d.
      -d 1,3       Uniquement les Pi n°1 et n°3 (numéros donnés par -l).
      -Setup       Une seule fois : installe la clé publique dans
                   /root/.ssh/authorized_keys de chaque Pi (demande le mot
                   de passe sudo du compte de la liste, une dernière fois).
      -Hosts h1,h2 Cible des hôtes précis (utilisateur@hôte) hors liste.
      -Jump awsmb  Passe par un rebond SSH (connexion directe par défaut).
      -Key chemin  Clé privée à utiliser.
      -?           Cette aide (Get-Help .\pia.ps1 -Examples : exemples).

    COMMANDES pia DU PI (à passer entre guillemets : .\pia.ps1 "pia etat")
      La commande est non interactive : ajouter -force (ou --oui) à celles
      qui posent une question de confirmation.

      pia version                    socle : pi-appliance, système, Docker, Traefik
      pia etat                       la console répond-elle, état des services
      pia catalogue [application]    applications installables (détail d'une app)
      pia catalogue [--etiquette NOM]... [--categorie NOM]
                    [--statut valide|beta] [--installables]   filtrer
      pia catalogue etiquettes       étiquettes, statuts et catégories
      pia catalogue relire           relire le catalogue en ligne tout de suite
      pia services                   services installés et leur état
      pia installer <application> [--nom NOM] [--acces NIVEAU]
                    [--param nom=valeur]... [--confirmer]
                                     NIVEAU : home-2fa, home-users, home,
                                     users-2fa, users, public
      pia compose <fichier|adresse|-> [--nom NOM] [--conteneur NOM]
                    [--port N] [--env FICHIER] [--confirmer]
                                     Docker Compose libre, hors marketplace
      pia desinstaller <service> [--effacer-donnees] [--oui]
      pia demarrer|arreter|redemarrer <service>
      pia acces <service> <niveau>   qui peut l'ouvrir (niveaux de pia installer)
      pia chemin <service> on|off    Compose libre publié sous /<service>/
      pia reglages <service>         réglages avancés : variables, ports, volumes
      pia reglages <service> [--conteneur NOM] [--var NOM=valeur]...
                    [--port PI:CONTENEUR[/udp]]... [--volume SOURCE:CIBLE[:ro]]...
                    [--retirer-var NOM]... [--retirer-port PI[/udp]]...
                    [--retirer-volume CIBLE]... [--confirmer]

      pia update [--oui]             installer la dernière version de pi-appliance
      pia update list                versions publiées, celle du Pi signalée
      pia update <version> [--oui]   installer cette version

      pia user list|show|add|edit|reset|2fa-off|delete
                                     comptes de la console (pia user : détail)

      pia mail                       envoi des e-mails du Pi : réglage actuel
      pia mail regler --serveur NOM [--securite starttls|tls] [--port N]
                    [--identifiant ID] [--expediteur ADRESSE] [--essai ADRESSE]
      pia mail essai <adresse>       e-mail d'essai
      pia mail effacer [--oui]       (pia mail aide : détail)

      pia ssh [etat]                 SSH en marche ? mots de passe ? clés ?
      pia ssh activer|desactiver [--oui]
      pia ssh cle liste [--utilisateur NOM]
      pia ssh cle ajouter "<clé publique>" | --fichier FICHIER [--utilisateur NOM]
      pia ssh cle retirer <numéro> [--utilisateur NOM]
      pia ssh mot-de-passe activer|desactiver

      pia aide                       aide complète de pia sur le Pi (man pia)

    EXEMPLES
      .\pia.ps1 -l
      .\pia.ps1 "pia status"
      .\pia.ps1 "pia update --oui"
      .\pia.ps1 "apt update && apt -y upgrade" -d 1,2
      .\pia.ps1 -Setup -d 3

.EXAMPLE
    .\pia.ps1 -l
    Liste numérotée des Pi avec leurs infos.

.EXAMPLE
    .\pia.ps1 "pia status"
    Lance la commande sur tous les Pi en parallèle.

.EXAMPLE
    .\pia.ps1 "pia update --oui"
    Installe la dernière version de pi-appliance sur tous les Pi, sans question.

.EXAMPLE
    .\pia.ps1 "uptime" -d 1,3
    Uniquement les Pi n°1 et n°3.

.EXAMPLE
    .\pia.ps1 -Setup
    Installe la clé dans le compte root de chaque Pi (une seule fois).
#>
param(
    [Parameter(Position = 0)]
    [string]$Command,

    # Installer la clé dans le compte root des Pi
    [switch]$Setup,

    # -l : afficher la liste numérotée des Pi
    [Alias('l')]
    [switch]$List,

    # -d : numéros des Pi à cibler (voir -l), ex. -d 1,3
    [Alias('d')]
    [int[]]$Id,

    # Par défaut : la liste $PiList ci-dessous
    [string[]]$Hosts,

    # Rebond optionnel (ex. -Jump awsmb) ; vide = connexion directe
    [string]$Jump = '',

    [string]$Key = 'C:\Users\gaym6331\OneDrive - orange.com\Documents\MEGA\key\Pi-appliance-key2026.openSSH'
)

# ===== Liste des Pi (utilisateur@hôte, utilisateur = compte sudo pour -Setup) =====
$PiList = @(
    ' pia-gmoulard@pi-issy1.local'
    ' pia-gmoulard@pi-issy2.local'
    'admin@vdl.moulard.org'
)
# ==================================================================================

$PiList = @($PiList | ForEach-Object { $_.Trim() } | Where-Object { $_ })

if (-not $List -and -not $Setup -and -not $Command) {
    Get-Help $PSCommandPath
    exit 0
}

if ($Id) {
    $bad = $Id | Where-Object { $_ -lt 1 -or $_ -gt $PiList.Count }
    if ($bad) {
        Write-Error "Numéro(s) inconnu(s) : $($bad -join ', ') (1 à $($PiList.Count), voir -l)"
        exit 1
    }
    $Hosts = $Id | Select-Object -Unique | ForEach-Object { $PiList[$_ - 1] }
}

if (-not $Hosts) { $Hosts = $PiList }
$Hosts = @($Hosts | ForEach-Object { $_.Trim() } | Where-Object { $_ })

if (-not (Test-Path -LiteralPath $Key)) {
    Write-Error "Clé introuvable : $Key"
    exit 1
}

function ConvertTo-B64([string]$s) {
    [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes(($s -replace "`r", '')))
}

# Commande distante SANS guillemets doubles (Windows PowerShell 5.1 les supprime
# en appelant ssh) : le script est décodé dans un fichier temporaire puis exécuté.
function New-RemoteCommand([string]$script, [string]$runner) {
    $b64 = ConvertTo-B64 $script
    "f=`$(mktemp); echo $b64 | base64 -d > `$f; $runner `$f; rc=`$?; rm -f `$f; exit `$rc"
}

$sshArgs = @('-i', $Key, '-o', 'IdentitiesOnly=yes')
if ($Jump) {
    # La clé est aussi utilisée pour le rebond
    $sshArgs += @('-o', "ProxyCommand=ssh -i `"$Key`" -o IdentitiesOnly=yes -W %h:%p $Jump")
}

# ---------- -l : liste numérotée + infos de chaque Pi (en parallèle) ----------
if ($List) {
    $infoScript = @'
echo "host=$(hostname)"
echo "model=$(tr -d '\0' < /proc/device-tree/model 2>/dev/null)"
. /etc/os-release 2>/dev/null; echo "os=$PRETTY_NAME"
echo "kernel=$(uname -r)"
echo "uptime=$(uptime -p | sed 's/^up //')"
echo "ip=$(hostname -I | awk '{print $1}')"
echo "disk=$(df -h / | awk 'NR==2{print $5" de "$2}')"
echo "pia=$(command -v pia >/dev/null 2>&1 && echo oui || echo non)"
echo "version=$(/usr/local/bin/pi-appliance -version 2>/dev/null || echo absent)"
'@
    $remote = New-RemoteCommand $infoScript 'bash'

    $infoJob = {
        param($n, $target, $sshArgs, $remote)
    # Sortie de ssh en UTF-8 (accents) et lignes de stderr en texte brut
    try { [Console]::OutputEncoding = New-Object Text.UTF8Encoding $false } catch {}
    function ConvertTo-Line {
        process {
            if ($_ -is [System.Management.Automation.ErrorRecord]) {
                $m = $_.Exception.Message
                if ($m -eq 'System.Management.Automation.RemoteException') { '' } else { $m }
            }
            else { "$_" }
        }
    }
        $root = 'root@' + ($target -replace '^.*@', '')
        $out = & ssh -T -o BatchMode=yes -o ConnectTimeout=5 @sshArgs $root $remote 2>&1 | ConvertTo-Line
        $rc = $LASTEXITCODE
        $r = [ordered]@{ N = $n; Pi = $target; Etat = ''; Hostname = ''; Modele = ''; OS = ''; Noyau = ''; Uptime = ''; IP = ''; Disque = ''; pia = ''; Version = '' }
        if ($rc -eq 0) {
            $r.Etat = 'OK'
            foreach ($l in $out) {
                if ($l -match '^(\w+)=(.*)$') {
                    switch ($Matches[1]) {
                        'host'   { $r.Hostname = $Matches[2] }
                        'model'  { $r.Modele = $Matches[2] -replace '^Raspberry Pi ', 'RPi ' }
                        'os'     { $r.OS = $Matches[2] }
                        'kernel' { $r.Noyau = $Matches[2] }
                        'uptime' { $r.Uptime = $Matches[2] }
                        'ip'     { $r.IP = $Matches[2] }
                        'disk'   { $r.Disque = $Matches[2] }
                        'pia'    { $r.pia = $Matches[2] }
                        'version' { $r.Version = $Matches[2] }
                    }
                }
            }
        }
        elseif (($out -join ' ') -match 'Permission denied|Too many authentication') { $r.Etat = 'clé root absente' }
        else { $r.Etat = 'injoignable' }
        [pscustomobject]$r
    }

    $targets = if ($Id) { $Id | Select-Object -Unique } else { 1..$PiList.Count }
    Write-Host "Interrogation de $(@($targets).Count) Pi en parallèle..." -ForegroundColor Cyan
    $jobs = foreach ($n in $targets) {
        Start-Job -ScriptBlock $infoJob -ArgumentList $n, $PiList[$n - 1], $sshArgs, $remote
    }
    try {
        $rows = $jobs | Wait-Job | Receive-Job | Select-Object * -ExcludeProperty PSComputerName, RunspaceId, PSShowComputerName
    }
    finally { $jobs | Remove-Job -Force }

    $rows | Sort-Object N |
        Format-Table N, Pi, Etat, Version, Hostname, Modele, OS, Noyau, Uptime, IP, Disque, pia -AutoSize -Wrap | Out-String -Width 4096 | Write-Host
    exit 0
}

$failed = @()

if ($Setup) {
    # ---------- Installation de la clé publique dans root ----------
    $pub = (& ssh-keygen -y -f $Key).Trim()
    if (-not $pub) { Write-Error 'Impossible de lire la clé publique.'; exit 1 }

    $setupScript = @"
set -e
mkdir -p /root/.ssh
chmod 700 /root/.ssh
touch /root/.ssh/authorized_keys
chmod 600 /root/.ssh/authorized_keys
if grep -qxF '$pub' /root/.ssh/authorized_keys; then
    echo 'Clé déjà présente.'
else
    echo '$pub' >> /root/.ssh/authorized_keys
    echo 'Clé ajoutée.'
fi
echo "PermitRootLogin = `$(sshd -T 2>/dev/null | awk '/^permitrootlogin/{print `$2}')"
"@
    $remote = New-RemoteCommand $setupScript "sudo -S -p '' bash"

    # Envoi du mot de passe vers ssh en UTF-8 sans BOM (accents possibles)
    $OutputEncoding = New-Object Text.UTF8Encoding $false
    $sec = Read-Host 'Mot de passe sudo (une dernière fois)' -AsSecureString
    $bstr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($sec)
    try { $pw = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($bstr) }
    finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($bstr) }

    $Title = 'Setup'
}
else {
    # ---------- Exécution de la commande en root, par clé ----------
    $remote = New-RemoteCommand $Command 'bash -l'
    $pw = $null
    $Title = $Command
}

# ---------- Lancement en parallèle (un job par Pi) ----------
$job = {
    param($target, $sshArgs, $remote, $pw, $isSetup)
    # Sortie de ssh en UTF-8 (accents) et lignes de stderr en texte brut
    try { [Console]::OutputEncoding = New-Object Text.UTF8Encoding $false } catch {}
    function ConvertTo-Line {
        process {
            if ($_ -is [System.Management.Automation.ErrorRecord]) {
                $m = $_.Exception.Message
                if ($m -eq 'System.Management.Automation.RemoteException') { '' } else { $m }
            }
            else { "$_" }
        }
    }
    $OutputEncoding = New-Object Text.UTF8Encoding $false
    $root = 'root@' + ($target -replace '^.*@', '')
    # -T : pas de terminal (exécution en parallèle) ; BatchMode : jamais de question bloquante
    $common = @('-T', '-o', 'BatchMode=yes') + $sshArgs

    if ($isSetup) {
        $pw | & ssh @common $target $remote 2>&1 | ConvertTo-Line
        $rc = $LASTEXITCODE
        if ($rc -eq 0) {
            # Vérifie que la connexion root par clé fonctionne
            & ssh @common $root 'echo Connexion root OK sur $(hostname)' 2>&1 | ConvertTo-Line
            $rc = $LASTEXITCODE
            if ($rc -ne 0) { 'Clé installée mais connexion root refusée (voir PermitRootLogin).' }
        }
    }
    else {
        & ssh @common $root $remote 2>&1 | ConvertTo-Line
        $rc = $LASTEXITCODE
    }
    "__RC__=$rc"
}

Write-Host "===== $Title sur $($Hosts.Count) Pi en parallèle =====" -ForegroundColor Cyan

$isSetup = [bool]$Setup
$jobs = @{}
foreach ($h in $Hosts) {
    $label = $h -replace '^.*@', ''
    $j = Start-Job -ScriptBlock $job -ArgumentList $h, $sshArgs, $remote, $pw, $isSetup
    $jobs[$j.Id] = @{ Job = $j; Host = $h; Label = $label; Rc = $null }
}
$pw = $null

# Affiche la sortie au fil de l'eau, préfixée par le nom du Pi
$width = ($jobs.Values | ForEach-Object { $_.Label.Length } | Measure-Object -Maximum).Maximum
try {
    do {
        $running = 0
        foreach ($e in $jobs.Values) {
            foreach ($line in (Receive-Job $e.Job)) {
                if ($line -match '^__RC__=(-?\d+)$') { $e.Rc = [int]$Matches[1]; continue }
                Write-Host ("[{0}] " -f $e.Label.PadRight($width)) -ForegroundColor Cyan -NoNewline
                Write-Host $line
            }
            if ($e.Job.State -eq 'Running') { $running++ }
        }
        if ($running) { Start-Sleep -Milliseconds 200 }
    } while ($running)

    # Dernières lignes éventuelles
    foreach ($e in $jobs.Values) {
        foreach ($line in (Receive-Job $e.Job)) {
            if ($line -match '^__RC__=(-?\d+)$') { $e.Rc = [int]$Matches[1]; continue }
            Write-Host ("[{0}] " -f $e.Label.PadRight($width)) -ForegroundColor Cyan -NoNewline
            Write-Host $line
        }
    }
}
finally {
    $jobs.Values | ForEach-Object { Remove-Job $_.Job -Force }
}

# ---------- Résumé ----------
Write-Host '===== Résumé =====' -ForegroundColor Cyan
foreach ($e in ($jobs.Values | Sort-Object Label)) {
    if ($e.Rc -eq 0) {
        Write-Host ("  OK     {0}" -f $e.Label) -ForegroundColor Green
    }
    else {
        Write-Host ("  ÉCHEC  {0} (code {1})" -f $e.Label, $(if ($null -eq $e.Rc) { '?' } else { $e.Rc })) -ForegroundColor Red
        $failed += $e.Host
    }
}

if ($failed.Count -gt 0) {
    Write-Host "Échec sur : $($failed -join ', ')" -ForegroundColor Red
    exit 1
}
