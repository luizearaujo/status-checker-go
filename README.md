# Status Sentinel (ou o nome que você escolher)

Ferramenta em **Go** para monitorar e avaliar páginas de status de diferentes serviços.  
O programa consome JSONs de status pages (como Cloudflare) e identifica automaticamente indicadores de saúde, falhas e atualizações em tempo real.


## 🛠️ Estrutura do JSON
Exemplo de resposta consumida:

```json
{
  "page": {
    "id": "yh6f0r4529hb",
    "name": "Cloudflare",
    "url": "https://www.cloudflarestatus.com",
    "time_zone": "Etc/UTC",
    "updated_at": "2025-11-18T14:55:40.662Z"
  },
  "status": {
    "indicator": "major",
    "description": "Partial System Outage"
  }
}
```