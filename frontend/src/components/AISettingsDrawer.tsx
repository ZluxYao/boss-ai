import { useEffect, useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Button, Drawer, Form, Input, Radio, Space, Tabs, message } from 'antd'
import { CopyOutlined, ApiOutlined, FileAddOutlined } from '@ant-design/icons'
import { api } from '../api/client'
import type { AISettings } from '../types'
import collectorScript from '../../../userscript/boss-ai-collector.user.js?raw'

export function AISettingsDrawer({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [form] = Form.useForm<AISettings>()
  const [collectorToken, setCollectorToken] = useState('')
  const settings = useQuery({ queryKey: ['ai-settings'], queryFn: api.aiSettings, enabled: open })
  useEffect(() => {
    if (!open) return
    api.collectorToken().then((value) => setCollectorToken(value.token))
    if (settings.data) {
      const value = 'settings' in settings.data && settings.data.settings ? settings.data.settings : settings.data as AISettings
      form.setFieldsValue({ ...value, apiKey: '' })
    }
  }, [open, settings.data, form])

  const save = useMutation({ mutationFn: api.saveAISettings, onSuccess: () => message.success('AI 配置已保存'), onError: (error: Error) => message.error(error.message) })
  const test = useMutation({ mutationFn: api.testAI, onSuccess: () => message.success('模型连接正常'), onError: (error: Error) => message.error(error.message) })
  const testCurrentSettings = async () => {
    const value = await form.validateFields()
    test.mutate(value)
  }
  const copyText = async (value: string, success: string) => {
    try {
      await navigator.clipboard.writeText(value)
      message.success(success)
    } catch {
      message.error('复制失败，请检查系统剪贴板权限')
    }
  }

  return <Drawer title="设置" width={560} open={open} onClose={onClose}>
    <Tabs items={[
      { key: 'ai', label: 'AI 接口', children: <Form<AISettings> form={form} layout="vertical" onFinish={(value) => save.mutate(value)}>
        <Form.Item name="provider" label="接口协议" rules={[{ required: true }]}><Radio.Group options={[{ value: 'openai', label: 'OpenAI-compatible' }, { value: 'anthropic', label: 'Anthropic' }]} /></Form.Item>
        <Form.Item name="baseUrl" label="Base URL"><Input placeholder="https://api.openai.com/v1" /></Form.Item>
        <Form.Item name="model" label="模型" rules={[{ required: true }]}><Input placeholder="gpt-5-mini / claude-sonnet-4-5" /></Form.Item>
        <Form.Item name="apiKey" label="API Key"><Input.Password placeholder="留空表示保留现有密钥" /></Form.Item>
        <Form.Item name="preference" label="岗位偏好"><Input.TextArea rows={8} placeholder="目标技术方向、必须技能、加分项和排除项" /></Form.Item>
        <Space><Button type="primary" htmlType="submit" loading={save.isPending}>保存</Button><Button icon={<ApiOutlined />} loading={test.isPending} onClick={testCurrentSettings}>测试连接</Button></Space>
      </Form> },
      { key: 'collector', label: '油猴连接', children: <div className="settings-section collector-settings">
        <section>
          <div className="settings-section-heading"><strong>Browser Worker</strong><span>v0.5.4</span></div>
          <Space wrap>
            <Button type="primary" icon={<FileAddOutlined />} onClick={() => copyText(collectorScript, '油猴脚本已复制')}>复制油猴脚本</Button>
            <Button icon={<CopyOutlined />} disabled={!collectorToken} onClick={() => copyText(collectorToken, '访问令牌已复制')}>复制访问令牌</Button>
          </Space>
        </section>
        <section>
          <label>访问令牌</label>
          <Input value={collectorToken} readOnly />
        </section>
        <section className="collector-guide">
          <h4>安装步骤</h4>
          <ol>
            <li>在 Chrome 或 Edge 安装 Tampermonkey。</li>
            <li>打开 Tampermonkey 管理面板，选择“添加新脚本”。</li>
            <li>点击上方“复制油猴脚本”，覆盖编辑器内容并保存。</li>
            <li>打开任意 BOSS 直聘页面，在油猴菜单中选择“配置 Boss AI 访问令牌”。</li>
            <li>点击“复制访问令牌”并粘贴，顶部状态变为“油猴在线”即安装完成。</li>
          </ol>
        </section>
      </div> },
    ]} />
  </Drawer>
}
