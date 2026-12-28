import { describe, expect, it } from 'vitest';
import '@testing-library/jest-dom/vitest';
import { render, screen } from '@testing-library/react';
import { FormProvider, useForm } from 'react-hook-form';

import {
  TOPSECRET_PROFILE_GROUPS,
  TOPSECRET_PROFILE_LABELS,
  TopSecretInboundSettingsSchema,
} from '@/schemas/protocols/inbound/topsecret';
import { Protocols } from '@/schemas/primitives';
import { createDefaultInboundSettings } from '@/lib/xray/inbound-defaults';
import { canEnableSniffing } from '@/lib/xray/protocol-capabilities';
import {
  genTopSecretLinks,
  genTopSecretConfig,
  genTopSecretLink,
  topsecretConfigFromLink,
} from '@/lib/xray/inbound-link';
import { parseLinkParts } from '@/lib/xray/link-label';
import type { Inbound } from '@/schemas/api/inbound';
import TopSecretFields from '@/pages/inbounds/form/protocols/topsecret';

function makeTopSecretInbound(overrides: Partial<Inbound> = {}): Inbound {
  return {
    id: 42,
    up: 0,
    down: 0,
    total: 0,
    remark: 'RU Node',
    enable: true,
    expiryTime: 0,
    listen: '',
    port: 44333,
    protocol: Protocols.TOPSECRET,
    shareAddrStrategy: 'node',
    shareAddr: '',
    settings: {
      socksPort: 0,
      serverPort: 44333,
      secretKey: 'TopSecretSharedKey',
      obfuscationProfile: 'yandex_telemost',
      bypassRU: true,
      shortId: '0102030405060708',
      realityDest: 'stun.l.google.com:19302',
    },
    tag: 'inbound-44333',
    sniffing: { enabled: false, destOverride: [], metadataOnly: false, routeOnly: false },
    ...overrides,
  } as Inbound;
}

describe('TopSecret protocol integration', () => {
  it('parses schema defaults and accepts socksPort 0 and 1024-65535', () => {
    const parsed = TopSecretInboundSettingsSchema.parse({});
    expect(parsed).toEqual({
      socksPort: 0,
      serverPort: 44333,
      secretKey: 'TopSecretSharedKey',
      obfuscationProfile: 'yandex_telemost',
      bypassRU: false,
      shortId: '0102030405060708',
      realityDest: 'stun.l.google.com:19302',
    });

    const withSocks = TopSecretInboundSettingsSchema.parse({
      socksPort: 10808,
      bypassRU: true,
      obfuscationProfile: 'kontur_talk',
      shortId: 'aabbccddeeff0011',
    });
    expect(withSocks.socksPort).toBe(10808);
    expect(withSocks.bypassRU).toBe(true);
    expect(withSocks.obfuscationProfile).toBe('kontur_talk');
  });

  it('registers all 11 obfuscation profiles across RU Whitelist and Global groups', () => {
    expect(TOPSECRET_PROFILE_GROUPS).toHaveLength(2);
    expect(TOPSECRET_PROFILE_GROUPS[0].options.map((o) => o.value)).toEqual([
      'yandex_telemost',
      'salute_jazz',
      'mts_link',
      'kontur_talk',
      'express',
    ]);
    expect(TOPSECRET_PROFILE_GROUPS[1].options.map((o) => o.value)).toEqual([
      'zoom',
      'google_meet',
      'discord',
      'ms_teams',
      'jitsi_meet',
      'global',
    ]);
    expect(Object.keys(TOPSECRET_PROFILE_LABELS)).toHaveLength(11);
  });

  it('provides defaults and disables xray sniffing', () => {
    const defaults = createDefaultInboundSettings('topsecret');
    expect(defaults).not.toBeNull();
    expect(TopSecretInboundSettingsSchema.safeParse(defaults).success).toBe(true);
    expect(canEnableSniffing({ protocol: 'topsecret' })).toBe(false);
  });

  it('generates ts:// share links, JSON config, and parses link labels cleanly', () => {
    const inbound = makeTopSecretInbound();
    const link = genTopSecretLink({
      inbound,
      address: 'vpn.example.com',
      port: 44333,
      remark: 'RU Node',
    });
    expect(link).toBe(
      'ts://TopSecretSharedKey@vpn.example.com:44333?profile=yandex_telemost&sid=0102030405060708&dest=stun.l.google.com%3A19302&bypass_ru=1#RU%20Node',
    );
    expect(genTopSecretLinks({ inbound, remark: 'RU Node', fallbackHostname: 'vpn.example.com' })).toEqual([
      { remark: 'RU Node', link },
    ]);

    const parts = parseLinkParts(link);
    expect(parts).toEqual({
      protocol: 'TopSecret',
      network: 'YANDEX_TELEMOST',
      security: 'REALITY',
      remark: 'RU Node',
      port: '44333',
    });

    const jsonCfg = JSON.parse(
      genTopSecretConfig({ inbound, address: 'vpn.example.com', port: 44333, remark: 'RU Node' }),
    ) as Record<string, unknown>;
    expect(jsonCfg).toMatchObject({
      protocol: 'topsecret',
      mode: 'client',
      listen_ip: '127.0.0.1',
      listen_port: 1080,
      remote_ip: 'vpn.example.com',
      remote_port: 44333,
      remark: 'RU Node',
      serverAddress: 'vpn.example.com',
      serverPort: 44333,
      socksPort: 0,
      secretKey: 'TopSecretSharedKey',
      obfuscationProfile: 'yandex_telemost',
      bypassRU: true,
      shortId: '0102030405060708',
      realityDest: 'stun.l.google.com:19302',
    });

    const roundTripped = JSON.parse(topsecretConfigFromLink(link)) as Record<string, unknown>;
    expect(roundTripped.serverAddress).toBe('vpn.example.com');
    expect(roundTripped.remote_ip).toBe('vpn.example.com');
    expect(roundTripped.bypassRU).toBe(true);
    expect(roundTripped.obfuscationProfile).toBe('yandex_telemost');
  });

  it('uses the effective TS port for direct exports', () => {
    const inbound = makeTopSecretInbound({ port: 41000 });
    const address = 'vpn.example.com';
    expect(genTopSecretLinks({ inbound, fallbackHostname: address })[0]?.link).toContain(`${address}:44333`);
    expect(JSON.parse(genTopSecretConfig({ inbound, address }))).toMatchObject({ remote_port: 44333 });
  });

  it('renders TopSecretFields with accessible form controls', () => {
    function Wrapper() {
      const methods = useForm({
        defaultValues: {
          settings: TopSecretInboundSettingsSchema.parse({}),
        },
      });
      return (
        <FormProvider {...methods}>
          <TopSecretFields />
        </FormProvider>
      );
    }

    render(<Wrapper />);
    expect(screen.getByLabelText('Secret Key')).toBeInTheDocument();
    expect(screen.getByLabelText('Reality Short ID')).toBeInTheDocument();
    expect(screen.getByLabelText('Reality Fallback STUN Dest')).toBeInTheDocument();
    expect(screen.getByLabelText('Upstream SOCKS5 Port')).toBeInTheDocument();
    expect(screen.getByRole('switch')).toBeInTheDocument();
    expect(screen.getByLabelText('Generate a secret key')).toBeInTheDocument();
    expect(screen.getByLabelText('Generate a Short ID')).toBeInTheDocument();
  });
});
