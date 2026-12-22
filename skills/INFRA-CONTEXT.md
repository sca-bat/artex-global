# Contexte Infrastructure Butterfly Scaleway

## Machines de la flotte (22 hosts)

### Groupe dev
- dev-lms-v3, scw-lmsv2-dev, hbx2

### Groupe papillon (PROD)
- dev-butterfly-email, scw-reglo-teach-front-new, scw-papillon-front-2, prod-papillon-db

### Groupe websites
- scw-websites-secure

### Groupe lms_critical (maintenance-only)
- scw-nfs, scw-prod-database, scw-preprod-database, scw-postgre

### Groupe lms_app
- scw-lms-v1-5, scw-lmsv1-4, scw-lms-v1-3b, scw-lms-v2-1, scw-sftp-af, scw-lms-v2-2, scw-admin-tools, scw-lms-tools, scw-lms-support-tools

### Autonome
- scw-ai-tower (192.168.1.39)

## Règle d accessibilité

Si une machine n est pas accessible pendant **2 semaines** :
1. Essayer de se connecter avec un **autre user** (ex: root, ubuntu, admin)
2. Si toujours inaccessible, la **considérer décommissionnée** et ne plus l inclure dans le périmètre de scan

## Notes
- L accès SSH se fait via le compte vibe-ro (clé dans ssh-agent)
- Certains hosts rejecting la clé vibe-ro : scw-admin-tools, scw-preprod-database
- hbx2, dev-butterfly-email, scw-papillon-front-2 sont inaccessibles depuis ai-tower
