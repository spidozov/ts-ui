import { z } from 'zod';

export interface TopSecretProfileOption {
  value: string;
  label: string;
}

export interface TopSecretProfileGroup {
  key: 'ru_whitelist' | 'global';
  label: string;
  options: readonly TopSecretProfileOption[];
}

export const TOPSECRET_PROFILE_GROUPS: readonly TopSecretProfileGroup[] = [
  {
    key: 'ru_whitelist',
    label: 'RU Whitelist (Белый список РФ)',
    options: [
      { value: 'yandex_telemost', label: 'Яндекс.Телемост (telemost.yandex.ru)' },
      { value: 'salute_jazz', label: 'SaluteJazz / Сбер (jazz.sber.ru)' },
      { value: 'mts_link', label: 'МТС Линк (mts-link.ru)' },
      { value: 'kontur_talk', label: 'Контур.Толк 4K (talk.kontur.ru)' },
      { value: 'express', label: 'eXpress (express.ms)' },
    ],
  },
  {
    key: 'global',
    label: 'Global (Мировые ВКС)',
    options: [
      { value: 'zoom', label: 'Zoom Meetings (zoom.us)' },
      { value: 'google_meet', label: 'Google Meet (meet.google.com)' },
      { value: 'discord', label: 'Discord Voice/Video (gateway.discord.gg)' },
      { value: 'ms_teams', label: 'Microsoft Teams (teams.microsoft.com)' },
      { value: 'jitsi_meet', label: 'Jitsi Meet WebRTC (meet.jit.si)' },
      { value: 'global', label: 'Стандартный RTP (global)' },
    ],
  },
];

export const TOPSECRET_PROFILE_LABELS: Readonly<Record<string, string>> = Object.fromEntries(
  TOPSECRET_PROFILE_GROUPS.flatMap((group) => group.options.map((opt) => [opt.value, opt.label])),
);

// TopSecret obfuscated RTP/WebRTC tunnel served by an external topsecret daemon.
export const TopSecretInboundSettingsSchema = z.object({
  socksPort: z.number().int().min(0).max(65535).default(0),
  serverPort: z.number().int().min(1).max(65535).default(44333).optional(),
  secretKey: z.string().min(1).default('TopSecretSharedKey'),
  obfuscationProfile: z.string().default('yandex_telemost'),
  bypassRU: z.boolean().default(false),
  shortId: z.string().default('0102030405060708'),
  realityDest: z.string().default('stun.l.google.com:19302'),
});

export type TopSecretInboundSettings = z.infer<typeof TopSecretInboundSettingsSchema>;
