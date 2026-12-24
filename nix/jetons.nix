# Jetons de synchronisation et clés temporaires communs au site d'administration (module admin) et au hub, tant que les deux tournent sur la même machine.
# Un dossier à eux, pour leur seul groupe : le groupe `fossil` ne doit pas pouvoir y écrire (un jeton ajouté là ouvre tous les droits de son adresse).
{
  config,
  pkgs,
  lib,
  ...
}: let
  dossier = "/var/lib/configmagic-jetons";
  # reprise, une seule fois, de ce que chacun avait fait de son côté (lancé par root avant les deux serveurs)
  reunir = pkgs.writeShellScript "configmagic-jetons-reprise" ''
    set -eu
    umask 007
    jq=${pkgs.jq}/bin/jq
    cu=${pkgs.coreutils}/bin
    [ ! -e ${dossier}/repris ] || exit 0
    for f in jetons.json access-keys.json; do
      for source in /var/lib/configmagic-admin/$f /var/lib/configmagic-hub/$f; do
        [ -s "$source" ] || continue
        if [ -s ${dossier}/$f ]; then $jq -s 'map(. // []) | add | unique_by(.id)' ${dossier}/$f "$source" > ${dossier}/$f.neuf; else $jq '. // []' "$source" > ${dossier}/$f.neuf; fi
        $cu/chgrp configmagic-jetons ${dossier}/$f.neuf
        $cu/chmod 0660 ${dossier}/$f.neuf
        $cu/mv ${dossier}/$f.neuf ${dossier}/$f
      done
    done
    $cu/touch ${dossier}/repris
  '';
in {
  options.services.configmagic.jetonsPartages = lib.mkOption {
    type = lib.types.bool;
    default = false;
    description = "Un jeton de synchronisation ou une clé faits sur le site d'administration valent sur le hub, et inversement. Les deux doivent être construits avec cette version ou une plus récente. À laisser après la bascule : les jetons restent au même endroit.";
  };

  config = lib.mkIf config.services.configmagic.jetonsPartages {
    users.groups.configmagic-jetons = {};
    systemd.tmpfiles.rules = ["d ${dossier} 2770 root configmagic-jetons -"];
    systemd.services.configmagic-jetons = {
      description = "Jetons et clés communs : reprise de l'existant";
      wantedBy = ["multi-user.target"];
      before = ["configmagic-admin.service" "configmagic-hub.service"];
      after = ["systemd-tmpfiles-setup.service"];
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
        ExecStart = reunir;
      };
    };
  };
}
