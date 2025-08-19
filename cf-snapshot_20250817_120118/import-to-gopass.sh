#!/usr/bin/env bash
# Import discovered Cloudflare configuration to gopass

set -euo pipefail

SNAPSHOT_DIR="$(dirname "$0")"

echo "Importing Cloudflare configuration to gopass..."

# Import user info
USER_EMAIL=$(jq -r '.result.email // "unknown"' "$SNAPSHOT_DIR/user.json")
USER_ID=$(jq -r '.result.id // "unknown"' "$SNAPSHOT_DIR/user.json")

echo "$USER_EMAIL" | gopass insert -f "cloudflare/user/email" 2>/dev/null
echo "$USER_ID" | gopass insert -f "cloudflare/user/id" 2>/dev/null

# Import accounts
for ACC_DIR in "$SNAPSHOT_DIR/accounts"/*; do
    if [[ -d "$ACC_DIR" ]]; then
        ACC_ID=$(basename "$ACC_DIR")
        ACC_NAME=$(jq -r '.result.name // "unknown"' "$ACC_DIR/account.json" 2>/dev/null || echo "unknown")
        
        echo "$ACC_ID" | gopass insert -f "cloudflare/accounts/$ACC_ID/id" 2>/dev/null
        echo "$ACC_NAME" | gopass insert -f "cloudflare/accounts/$ACC_ID/name" 2>/dev/null
        
        # Import zones for this account
        if [[ -f "$ACC_DIR/zones.json" ]]; then
            jq -r '.[].id' "$ACC_DIR/zones.json" 2>/dev/null | while read -r Z; do
                if [[ -f "$ACC_DIR/zones/$Z/zone.json" ]]; then
                    ZONE_NAME=$(jq -r '.result.name // "unknown"' "$ACC_DIR/zones/$Z/zone.json" 2>/dev/null)
                    ZONE_KEY=$(echo "$ZONE_NAME" | sed 's/\./-/g')
                    
                    echo "$Z" | gopass insert -f "cloudflare/zones/$ZONE_KEY/zone-id" 2>/dev/null
                    echo "$ACC_ID" | gopass insert -f "cloudflare/zones/$ZONE_KEY/account-id" 2>/dev/null
                    echo "$ZONE_NAME" | gopass insert -f "cloudflare/zones/$ZONE_KEY/name" 2>/dev/null
                    
                    echo "✓ Imported $ZONE_NAME"
                fi
            done
        fi
    fi
done

echo "Import complete!"
