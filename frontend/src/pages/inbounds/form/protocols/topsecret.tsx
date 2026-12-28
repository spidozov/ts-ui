import { useId } from 'react';
import { Button, Form, Input, InputNumber, Select, Space, Switch } from 'antd';
import { ReloadOutlined } from '@ant-design/icons';
import { useFormContext } from 'react-hook-form';
import { useTranslation } from 'react-i18next';

import { FormField } from '@/components/form/rhf';
import { TOPSECRET_PROFILE_GROUPS } from '@/schemas/protocols/inbound/topsecret';
import { RandomUtil } from '@/utils';

export default function TopSecretFields() {
  const uid = useId();
  const { setValue } = useFormContext();
  const { t } = useTranslation(undefined, { keyPrefix: 'pages.xray.topsecret' });
  const profileOptions = TOPSECRET_PROFILE_GROUPS.map((group) => ({
    label: t(group.key === 'ru_whitelist' ? 'ruWhitelist' : 'globalProfiles'),
    options: group.options,
  }));

  return (
    <>
      <FormField
        name={['settings', 'obfuscationProfile']}
        label={t('obfuscationProfile')}
      >
        <Select options={profileOptions} showSearch optionFilterProp="label" />
      </FormField>

      <Form.Item htmlFor={`${uid}-secretKey`} label={t('secretKey')} required>
        <Space.Compact block>
          <FormField name={['settings', 'secretKey']} noStyle>
            <Input.Password
              id={`${uid}-secretKey`}
              placeholder="TopSecretSharedKey"
              style={{ width: 'calc(100% - 36px)' }}
            />
          </FormField>
          <Button
            aria-label={t('generateSecretKey')}
            icon={<ReloadOutlined aria-hidden />}
            onClick={() =>
              setValue('settings.secretKey', RandomUtil.randomSeq(16), { shouldDirty: true })
            }
            title={t('generateSecretKey')}
          />
        </Space.Compact>
      </Form.Item>

      <Form.Item htmlFor={`${uid}-shortId`} label={t('shortId')}>
        <Space.Compact block>
          <FormField name={['settings', 'shortId']} noStyle>
            <Input
              id={`${uid}-shortId`}
              placeholder="0102030405060708"
              style={{ width: 'calc(100% - 36px)' }}
            />
          </FormField>
          <Button
            aria-label={t('generateShortId')}
            icon={<ReloadOutlined aria-hidden />}
            onClick={() =>
              setValue('settings.shortId', RandomUtil.randomSeq(16, { type: 'hex' }), {
                shouldDirty: true,
              })
            }
            title={t('generateShortId')}
          />
        </Space.Compact>
      </Form.Item>

      <FormField
        name={['settings', 'realityDest']}
        label={t('realityDest')}
      >
        <Input placeholder="stun.l.google.com:19302" />
      </FormField>

      <FormField
        name={['settings', 'socksPort']}
        label={t('socksPort')}
        tooltip={t('socksPortHint')}
      >
        <InputNumber min={0} max={65535} placeholder="0" style={{ width: '100%' }} />
      </FormField>

      <FormField
        name={['settings', 'bypassRU']}
        label={t('bypassRU')}
        valueProp="checked"
      >
        <Switch />
      </FormField>
    </>
  );
}
