import React from 'react';

export interface RadioGroupProps {
  children: React.ReactNode;
  className?: string;
  label?: string;
}

export const RadioGroup: React.FC<RadioGroupProps> = ({
  children,
  className,
  label,
}) => {
  return (
    <div className={className}>
      {label && <label className="block text-sm font-medium text-gray-700 mb-2">{label}</label>}
      <div className="space-y-2">{children}</div>
    </div>
  );
};