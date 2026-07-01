import { createContext, useContext } from 'react';
import { View, ViewProps } from 'react-native';
import { Text } from './text';

const CardContext = createContext({ selected: false });

type CardProps = ViewProps & {
  selected?: boolean;
  accent?: boolean;
};

export function Card({ className, children, selected = false, accent = false, ...props }: CardProps) {
  return (
    <CardContext.Provider value={{ selected }}>
      <View
        className={`rounded-2xl border overflow-hidden ${
          selected
            ? 'bg-primary-subtle border-primary-subtle-border'
            : 'bg-card border-border'
        } ${className ?? ''}`}
        {...props}
      >
        {accent && <View className="h-[3px] bg-primary" />}
        <View className="flex-row">
          {selected && <View className="w-[3px] bg-primary" />}
          <View className="flex-1 p-4">
            {children}
          </View>
        </View>
      </View>
    </CardContext.Provider>
  );
}

export function CardHeader({ className, children, ...props }: ViewProps) {
  return (
    <View className={`mb-3 ${className ?? ''}`} {...props}>
      {children}
    </View>
  );
}

export function CardTitle({ children, className }: { children: React.ReactNode; className?: string }) {
  const { selected } = useContext(CardContext);
  return (
    <Text className={`text-subhead font-semibold ${selected ? 'text-card-selected-title' : 'text-foreground'} ${className ?? ''}`}>
      {children}
    </Text>
  );
}

export function CardContent({ className, children, ...props }: ViewProps) {
  return (
    <View className={className} {...props}>
      {children}
    </View>
  );
}
