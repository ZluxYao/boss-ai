import { Component, type ErrorInfo, type ReactNode } from 'react'
import { Button, Result } from 'antd'
import { ReloadOutlined } from '@ant-design/icons'

interface Props { children: ReactNode }
interface State { error: Error | null }

// 将栏目渲染异常限制在内容区，避免单个坏数据导致整个客户端白屏。
export class PageErrorBoundary extends Component<Props, State> {
  state: State = { error: null }

  static getDerivedStateFromError(error: Error): State {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('栏目渲染失败', error, info)
  }

  render() {
    if (this.state.error) {
      return <Result
        status="error"
        title="页面加载失败"
        subTitle={this.state.error.message || '遇到了无法显示的数据，请重试。'}
        extra={<Button type="primary" icon={<ReloadOutlined />} onClick={() => this.setState({ error: null })}>重试当前页面</Button>}
      />
    }
    return this.props.children
  }
}
