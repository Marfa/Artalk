import EditorPlugin from './_plug'
import type PlugKit from './_kit'
import { normalizeURL } from '@/lib/utils'

export default class HeaderLink extends EditorPlugin {
  constructor(kit: PlugKit) {
    super(kit)

    const onLinkChange = ({ field }: { field: string }) => {
      if (field === 'link') this.onLinkInputChange()
    }

    // bind events
    this.kit.useMounted(() => {
      this.kit.useEvents().on('header-change', onLinkChange)
    })

    this.kit.useUnmounted(() => {
      this.kit.useEvents().off('header-change', onLinkChange)
    })
  }

  private onLinkInputChange() {
    const link = normalizeURL(this.kit.useUI().$link.value)
    if (link !== this.kit.useUI().$link.value) {
      this.kit.useUI().$link.value = link
      this.kit.useUser().update({ link })
    }
  }
}
