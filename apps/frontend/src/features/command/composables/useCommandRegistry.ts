import { ref } from 'vue';

export interface Command {
  id: string;
  name: string;
  action: () => void;
  shortcut?: string[];
}

const commands = ref<Command[]>([]);

export function useCommandRegistry() {
  function register(command: Command) {
    if (!commands.value.find(c => c.id === command.id)) {
      commands.value.push(command);
    }
  }

  function unregister(id: string) {
    commands.value = commands.value.filter(c => c.id !== id);
  }

  return {
    commands,
    register,
    unregister
  };
}
