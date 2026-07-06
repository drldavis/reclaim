import { useRef } from 'react';
import { TextInput } from 'react-native';

// Wires up "press Enter to move to the next field" for a form: pass a field's
// name to registerRef as its ref prop, then call focusField(nextName) from
// onSubmitEditing.
export function useFieldFocus<Field extends string>() {
  const refs = useRef<Partial<Record<Field, TextInput | null>>>({});

  const registerRef = (name: Field) => (ref: TextInput | null) => {
    refs.current[name] = ref;
  };

  const focusField = (name: Field) => {
    refs.current[name]?.focus();
  };

  return { registerRef, focusField };
}
