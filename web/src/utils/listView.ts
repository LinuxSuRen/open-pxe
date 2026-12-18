import { ref } from 'vue'

export type ListView = 'table' | 'cards'

export function useListView(key: string) {
  const stored = localStorage.getItem(`openpxe:list-view:${key}`)
  const initial: ListView = stored === 'table' || stored === 'cards' ? stored : window.innerWidth < 1024 ? 'cards' : 'table'
  const view = ref<ListView>(initial)
  function setView(next: ListView) {
    view.value = next
    localStorage.setItem(`openpxe:list-view:${key}`, next)
  }
  return { view, setView }
}
