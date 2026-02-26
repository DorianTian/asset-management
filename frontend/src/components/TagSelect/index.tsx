import React, { useEffect, useState } from 'react';
import { Select, Tag as AntTag } from 'antd';
import { listTags, type Tag } from '../../api/tag';

interface TagSelectProps {
  value?: string[];
  onChange?: (value: string[]) => void;
  placeholder?: string;
}

function flattenTags(tags: Tag[]): Array<{ fqnHash: string; fqn: string; name: string }> {
  const result: Array<{ fqnHash: string; fqn: string; name: string }> = [];
  for (const tag of tags) {
    result.push({ fqnHash: tag.fqn_hash, fqn: tag.fqn, name: tag.name });
    if (tag.children) {
      result.push(...flattenTags(tag.children));
    }
  }
  return result;
}

const TagSelect: React.FC<TagSelectProps> = ({ value, onChange, placeholder }) => {
  const [tags, setTags] = useState<Array<{ fqnHash: string; fqn: string; name: string }>>([]);

  useEffect(() => {
    listTags().then((res: any) => {
      setTags(flattenTags(res.data || []));
    });
  }, []);

  return (
    <Select
      mode="multiple"
      value={value}
      onChange={onChange}
      placeholder={placeholder || '选择标签'}
      style={{ width: '100%' }}
      options={tags.map((t) => ({ label: t.fqn, value: t.fqnHash }))}
      tagRender={(props) => {
        const tag = tags.find((t) => t.fqnHash === props.value);
        return (
          <AntTag closable={props.closable} onClose={props.onClose} style={{ marginRight: 3 }}>
            {tag?.fqn || props.value}
          </AntTag>
        );
      }}
    />
  );
};

export default TagSelect;
